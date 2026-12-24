// Names the functions and patch sites the mod knows about, in a Ghidra program of mgsvtpp.exe 1.0.15.3.
//
// Reads hook/src/mgsvtpp_addresses_1_0_15_3_en.h (functions, including commented-out entries) and
// hook/src/dynamitePatches.cpp (byte patches). Each function gets its name; each patch site gets a label,
// a comment with its description and a bookmark, and its expected bytes are checked against the program.
// The named 1.0.15.3 program is the source side for Version Tracking against 1.0.15.4.
//
// GUI: run from the Script Manager and pick the repository's hook/src folder.
// Headless: analyzeHeadless <project dir> <project> -process <program> -postScript ImportDynamiteSymbols.java <hook/src>
//
// @category frozeniron
// @runtime Java

import java.io.File;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.util.ArrayList;
import java.util.HashSet;
import java.util.List;
import java.util.Set;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Function;
import ghidra.program.model.symbol.SourceType;
import ghidra.program.model.symbol.Symbol;
import ghidra.program.model.symbol.SymbolTable;

public class ImportDynamiteSymbols extends GhidraScript {

    private static final String ADDRESS_TABLE = "mgsvtpp_addresses_1_0_15_3_en.h";
    private static final String PATCH_TABLE = "dynamitePatches.cpp";
    private static final String BOOKMARK_CATEGORY = "frozeniron";

    // {"Name", 0x14d9ba3b0},   optionally commented out with //
    private static final Pattern FUNCTION_ENTRY =
        Pattern.compile("^\\s*(//)?\\s*\\{\"([A-Za-z0-9_:]+)\",\\s*0x([0-9a-fA-F]+)\\}");

    // .address = 0x..., .expected = {...}, .patch = {...}, .description = "..." "...",
    private static final Pattern PATCH_ENTRY = Pattern.compile(
        "\\.address\\s*=\\s*0x([0-9a-fA-F]+)\\s*,\\s*" +
        "\\.expected\\s*=\\s*\\{([^}]*)\\}[^.]*" +
        "\\.patch\\s*=\\s*\\{([^}]*)\\}[^.]*" +
        "\\.description\\s*=\\s*((?:\"(?:[^\"\\\\]|\\\\.)*\"\\s*)+)",
        Pattern.DOTALL);

    // Any other patch site, e.g. the master server URL, whose bytes are built at runtime.
    private static final Pattern OTHER_PATCH_ENTRY = Pattern.compile(
        "\\.address\\s*=\\s*0x([0-9a-fA-F]+)\\s*,[^}]*?\\.description\\s*=\\s*\"((?:[^\"\\\\]|\\\\.)*)\"",
        Pattern.DOTALL);

    private final List<String> problems = new ArrayList<>();

    @Override
    protected void run() throws Exception {
        File dir = getScriptArgs().length > 0
            ? new File(getScriptArgs()[0])
            : askDirectory("Select the repository's hook/src folder", "Import");

        int[] functions = importFunctions(new File(dir, ADDRESS_TABLE));
        int[] patches = importPatches(new File(dir, PATCH_TABLE));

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

            if (!currentProgram.getMemory().contains(addr)) {
                problems.add(name + " at " + addr + ": address is outside the program");
                counts[2]++;
                continue;
            }

            Function f = getFunctionAt(addr);
            if (f == null) {
                disassemble(addr);
                f = createFunction(addr, null);
            }
            if (f == null) {
                problems.add(name + " at " + addr + ": no function there and one couldn't be created; labeled only");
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

    /** Returns {labeled, mismatched}. */
    private int[] importPatches(File file) throws Exception {
        int[] counts = new int[2];
        String source = new String(Files.readAllBytes(file.toPath()), StandardCharsets.UTF_8);
        // Drop commented-out lines so disabled patches aren't imported.
        source = source.replaceAll("(?m)^\\s*//.*$", "");

        Set<String> seen = new HashSet<>();
        Matcher m = PATCH_ENTRY.matcher(source);
        int index = 0;
        while (m.find()) {
            index++;
            seen.add(m.group(1).toLowerCase());
            Address addr = toAddr(Long.parseUnsignedLong(m.group(1), 16));
            List<Integer> expected = parseBytes(m.group(2));
            String description = joinStringLiterals(m.group(4));
            String name = String.format("patch_%02d", index);

            if (!currentProgram.getMemory().contains(addr)) {
                problems.add(name + " at " + addr + ": address is outside the program");
                continue;
            }

            label(addr, name, false);
            setPreComment(addr, name + ": " + description + "\nexpects " + hex(expected) + ", patches " +
                m.group(3).replaceAll("\\s+", " ").trim());
            createBookmark(addr, BOOKMARK_CATEGORY, name + ": " + description);
            counts[0]++;

            byte[] actual = getBytes(addr, expected.size());
            for (int i = 0; i < expected.size(); i++) {
                if ((actual[i] & 0xff) != expected.get(i)) {
                    problems.add(name + " at " + addr + ": expected " + hex(expected) + " but found " + hex(actual));
                    counts[1]++;
                    break;
                }
            }
        }

        // Patch sites whose bytes are built at runtime: label them, nothing to check.
        Matcher other = OTHER_PATCH_ENTRY.matcher(source);
        while (other.find()) {
            if (!seen.add(other.group(1).toLowerCase())) {
                continue;
            }
            index++;
            Address addr = toAddr(Long.parseUnsignedLong(other.group(1), 16));
            String name = String.format("patch_%02d", index);
            if (!currentProgram.getMemory().contains(addr)) {
                problems.add(name + " at " + addr + ": address is outside the program");
                continue;
            }
            label(addr, name, false);
            setPreComment(addr, name + ": " + other.group(2) + " (bytes built at runtime)");
            createBookmark(addr, BOOKMARK_CATEGORY, name + ": " + other.group(2));
            counts[0]++;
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

    private static List<Integer> parseBytes(String list) {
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
