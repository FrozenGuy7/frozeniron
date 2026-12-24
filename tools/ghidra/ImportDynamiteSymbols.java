// Names the functions and patch sites the mod knows about, in a Ghidra program of mgsvtpp.exe 1.0.15.3 or 1.0.15.4.
//
// Detects the version from the PE header, then reads hook/src/mgsvtpp_addresses_<version>_en.h (functions, including
// commented-out entries) and hook/src/dynamitePatches.cpp (byte patches, ByVersion(1.0.15.3, 1.0.15.4) addresses).
// Each function gets its name; each patch site gets a label, a comment with its description and a bookmark, and its
// expected bytes are checked against the program. Works on an unanalyzed import too: missing functions are created.
//
// GUI: run from the Script Manager and pick the repository's hook/src folder.
// Headless: analyzeHeadless <project dir> <project> -process <program> -postScript ImportDynamiteSymbols.java <hook/src>
//           [1.0.15.3|1.0.15.4]   (the version argument overrides detection)
//
// @category frozeniron
// @runtime Java

import java.io.File;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.util.ArrayList;
import java.util.List;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Function;
import ghidra.program.model.symbol.SourceType;
import ghidra.program.model.symbol.Symbol;
import ghidra.program.model.symbol.SymbolTable;

public class ImportDynamiteSymbols extends GhidraScript {

    private static final String PATCH_TABLE = "dynamitePatches.cpp";
    private static final String[] VERSIONS = {"1.0.15.3", "1.0.15.4"};
    private static final long[] PE_TIMESTAMPS = {1613108497L, 1783412888L};
    private static final String BOOKMARK_CATEGORY = "frozeniron";

    // {"Name", 0x14d9ba3b0},   optionally commented out with //
    private static final Pattern FUNCTION_ENTRY =
        Pattern.compile("^\\s*(//)?\\s*\\{\"([A-Za-z0-9_:]+)\",\\s*0x([0-9a-fA-F]+)\\}");

    // .address = ByVersion(0x<1.0.15.3>, 0x<1.0.15.4>),
    private static final Pattern BY_VERSION =
        Pattern.compile("^\\s*0x([0-9a-fA-F]+)\\s*,\\s*0x([0-9a-fA-F]+)\\s*\\)");
    private static final Pattern DESCRIPTION =
        Pattern.compile("\\.description\\s*=\\s*((?:\"(?:[^\"\\\\]|\\\\.)*\"\\s*)+)");
    private static final Pattern EXPECTED = Pattern.compile("\\.expected\\s*=(.*?)\\.patch\\s*=", Pattern.DOTALL);
    private static final Pattern PATCH = Pattern.compile("\\.patch\\s*=\\s*\\{([^}]*)\\}");
    private static final Pattern BRACES = Pattern.compile("\\{([^}]*)\\}");

    private final List<String> problems = new ArrayList<>();

    @Override
    protected void run() throws Exception {
        String[] args = getScriptArgs();
        File dir = args.length > 0
            ? new File(args[0])
            : askDirectory("Select the repository's hook/src folder", "Import");

        int version = args.length > 1 ? java.util.Arrays.asList(VERSIONS).indexOf(args[1]) : detectVersion();
        if (version < 0) {
            printerr("Unknown game version: not mgsvtpp.exe 1.0.15.3 or 1.0.15.4. Pass the version as the second argument.");
            return;
        }
        println("Game version " + VERSIONS[version]);

        String table = "mgsvtpp_addresses_" + VERSIONS[version].replace('.', '_') + "_en.h";
        int[] functions = importFunctions(new File(dir, table));
        int[] patches = importPatches(new File(dir, PATCH_TABLE), version);

        println(String.format("Functions: %d named (%d active, %d commented out), %d failed",
            functions[0] + functions[1], functions[0], functions[1], functions[2]));
        println(String.format("Patches: %d labeled, %d with expected bytes that don't match", patches[0], patches[1]));
        for (String p : problems) {
            println("PROBLEM: " + p);
        }
    }

    /** Returns {active named, commented named, failed}. */
    private int[] importFunctions(File file) throws Exception {
        int[] counts = new int[3];
        for (String line : Files.readAllLines(file.toPath(), StandardCharsets.UTF_8)) {
            Matcher m = FUNCTION_ENTRY.matcher(line);
            if (!m.find()) {
                continue;
            }
            boolean commented = m.group(1) != null;
            String name = m.group(2);
            Address addr = toAddr(Long.parseUnsignedLong(m.group(3), 16));
            String unused = commented ? " (commented out in the table, unused by the mod)" : "";

            if (!currentProgram.getMemory().contains(addr)) {
                problems.add(name + " at " + addr + ": address is outside the program" + unused);
                counts[2]++;
                continue;
            }

            Function f = getFunctionAt(addr);
            if (f == null) {
                disassemble(addr);
                f = createFunction(addr, null);
            }
            if (f == null) {
                problems.add(name + " at " + addr + ": no function there and one couldn't be created; labeled only" + unused);
                label(addr, name, true);
                counts[2]++;
                continue;
            }

            if (f.getSymbol().getSource() == SourceType.DEFAULT) {
                f.setName(name, SourceType.IMPORTED);
            } else if (!f.getName().equals(name)) {
                label(addr, name, false); // second name for the same address
            }
            createBookmark(addr, BOOKMARK_CATEGORY, (commented ? "unused by the mod: " : "hooked or called: ") + name);
            counts[commented ? 1 : 0]++;
        }
        return counts;
    }

    /** Index into VERSIONS of the program, from the PE header's timestamp; -1 if unknown. */
    private int detectVersion() throws Exception {
        Address base = currentProgram.getImageBase();
        int peHeader = getInt(base.add(0x3c));
        long timestamp = getInt(base.add(peHeader + 8)) & 0xffffffffL;
        for (int i = 0; i < PE_TIMESTAMPS.length; i++) {
            if (PE_TIMESTAMPS[i] == timestamp) {
                return i;
            }
        }
        println("PE timestamp " + timestamp + " is not a known game version");
        return -1;
    }

    /** Returns {labeled, mismatched}. */
    private int[] importPatches(File file, int version) throws Exception {
        int[] counts = new int[2];
        String source = new String(Files.readAllBytes(file.toPath()), StandardCharsets.UTF_8);
        // Drop commented-out lines so disabled patches aren't imported.
        source = source.replaceAll("(?m)^\\s*//.*$", "");

        String[] entries = source.split("ByVersion\\(");
        int index = 0;
        for (int i = 1; i < entries.length; i++) {
            Matcher a = BY_VERSION.matcher(entries[i]);
            if (!a.find()) {
                continue;
            }
            index++;
            Address addr = toAddr(Long.parseUnsignedLong(a.group(version + 1), 16));
            String name = String.format("patch_%02d", index);
            Matcher d = DESCRIPTION.matcher(entries[i]);
            String description = d.find() ? joinStringLiterals(d.group(1)) : "?";

            if (!currentProgram.getMemory().contains(addr)) {
                problems.add(name + " at " + addr + ": address is outside the program");
                continue;
            }
            label(addr, name, false);
            createBookmark(addr, BOOKMARK_CATEGORY, name + ": " + description);
            counts[0]++;

            // Expected bytes: {both versions}, or "v == V1_0_15_4 ? {1.0.15.4} : {1.0.15.3}", or a variable for the
            // master server URL, whose bytes are built at runtime.
            String code = entries[i].replaceAll("//[^\\n]*", "");
            Matcher e = EXPECTED.matcher(code);
            List<String> vectors = new ArrayList<>();
            if (e.find()) {
                Matcher b = BRACES.matcher(e.group(1));
                while (b.find()) {
                    vectors.add(b.group(1));
                }
            }
            if (vectors.isEmpty()) {
                setPreComment(addr, name + ": " + description + " (bytes built at runtime)");
                continue;
            }

            List<Integer> expected = parseByteList(vectors.size() == 2 ? vectors.get(version == 1 ? 0 : 1) : vectors.get(0));
            Matcher p = PATCH.matcher(code);
            String patch = p.find() ? p.group(1).replaceAll("\\s+", " ").trim() : "?";
            setPreComment(addr, name + ": " + description + "\nexpects " + hex(expected) + ", patches " + patch);

            byte[] actual = getBytes(addr, expected.size());
            for (int j = 0; j < expected.size(); j++) {
                if ((actual[j] & 0xff) != expected.get(j)) {
                    problems.add(name + " at " + addr + ": expected " + hex(expected) + " but found " + hex(actual));
                    counts[1]++;
                    break;
                }
            }
        }
        return counts;
    }

    private void label(Address addr, String name, boolean primary) throws Exception {
        SymbolTable st = currentProgram.getSymbolTable();
        for (Symbol s : st.getSymbols(addr)) {
            if (s.getName().equals(name)) {
                return;
            }
        }
        Symbol s = st.createLabel(addr, name, SourceType.IMPORTED);
        if (primary) {
            s.setPrimary();
        }
    }

    private static List<Integer> parseByteList(String list) {
        List<Integer> out = new ArrayList<>();
        for (String part : list.split(",")) {
            String p = part.replaceAll("//.*", "").trim();
            if (!p.isEmpty()) {
                out.add(Integer.decode(p) & 0xff);
            }
        }
        return out;
    }

    private static String joinStringLiterals(String literals) {
        StringBuilder sb = new StringBuilder();
        Matcher m = Pattern.compile("\"((?:[^\"\\\\]|\\\\.)*)\"").matcher(literals);
        while (m.find()) {
            sb.append(m.group(1));
        }
        return sb.toString();
    }

    private static String hex(List<Integer> bytes) {
        StringBuilder sb = new StringBuilder();
        for (int b : bytes) {
            sb.append(String.format("%02x ", b));
        }
        return sb.toString().trim();
    }

    private static String hex(byte[] bytes) {
        StringBuilder sb = new StringBuilder();
        for (byte b : bytes) {
            sb.append(String.format("%02x ", b & 0xff));
        }
        return sb.toString().trim();
    }
}
