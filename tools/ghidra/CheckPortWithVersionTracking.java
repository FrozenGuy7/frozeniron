// Checks the 1.0.15.4 address table against a Version Tracking session from 1.0.15.3 to 1.0.15.4, and suggests
// 1.0.15.4 addresses for the functions that table doesn't have yet.
//
// For each function in hook/src/mgsvtpp_addresses_1_0_15_3_en.h (including commented-out ones), it looks up the
// session's function matches for the 1.0.15.3 address and compares them with the 1.0.15.4 table:
//   AGREE      the accepted match, or a candidate when nothing was accepted, is the ported address
//   DISAGREE   the accepted match is a different address; check that function by hand
//   UNMATCHED  the session has no match for it (the port can still be right; the matchers are conservative)
//   SUGGEST    not in the 1.0.15.4 table (or commented out there), and the session accepted a match
// Writes every row to a CSV and prints the DISAGREE rows and the totals.
//
// Headless, after AutoVersionTrackingScript.java has made the session:
//   analyzeHeadless <project dir> <project> -process <destination program> -noanalysis -readOnly
//     -postScript CheckPortWithVersionTracking.java <hook/src> <session path, e.g. /vt_1.0.15.3_to_1.0.15.4> <out.csv>
//
// @category frozeniron
// @runtime Java

import java.io.File;
import java.io.PrintWriter;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

import ghidra.app.script.GhidraScript;
import ghidra.feature.vt.api.main.VTAssociation;
import ghidra.feature.vt.api.main.VTAssociationStatus;
import ghidra.feature.vt.api.main.VTAssociationType;
import ghidra.feature.vt.api.main.VTMatch;
import ghidra.feature.vt.api.main.VTSession;
import ghidra.framework.model.DomainFile;
import ghidra.program.model.address.Address;
import ghidra.program.model.address.AddressSpace;

public class CheckPortWithVersionTracking extends GhidraScript {

    // {"Name", 0x14d9ba3b0},   optionally commented out with //
    private static final Pattern FUNCTION_ENTRY =
        Pattern.compile("^\\s*(//)?\\s*\\{\"([A-Za-z0-9_:]+)\",\\s*0x([0-9a-fA-F]+)\\}");

    private record Entry(long address, boolean commented) {}

    private static Map<String, Entry> readTable(File file) throws Exception {
        Map<String, Entry> table = new LinkedHashMap<>();
        for (String line : Files.readAllLines(file.toPath(), StandardCharsets.UTF_8)) {
            Matcher m = FUNCTION_ENTRY.matcher(line);
            if (m.find()) {
                table.putIfAbsent(m.group(2), new Entry(Long.parseUnsignedLong(m.group(3), 16), m.group(1) != null));
            }
        }
        return table;
    }

    @Override
    protected void run() throws Exception {
        String[] args = getScriptArgs();
        if (args.length < 3) {
            printerr("usage: CheckPortWithVersionTracking.java <hook/src> <session path> <out.csv>");
            return;
        }
        Map<String, Entry> before = readTable(new File(args[0], "mgsvtpp_addresses_1_0_15_3_en.h"));
        Map<String, Entry> after = readTable(new File(args[0], "mgsvtpp_addresses_1_0_15_4_en.h"));

        DomainFile sessionFile = state.getProject().getProjectData().getFile(args[1]);
        if (sessionFile == null) {
            printerr("PROBLEM: no session at " + args[1]);
            return;
        }
        // A VT session can't be opened read-only. This script changes nothing and never saves the session. The session
        // links itself to the destination program, which fails while the script's transaction on it is open.
        end(false);
        VTSession session = (VTSession) sessionFile.getDomainObject(this, false, false, monitor);
        try {
            check(session, before, after, new File(args[2]));
        }
        finally {
            session.release(this);
        }
    }

    private void check(VTSession session, Map<String, Entry> before, Map<String, Entry> after, File out)
            throws Exception {
        AddressSpace srcSpace = session.getSourceProgram().getAddressFactory().getDefaultAddressSpace();
        Map<String, Integer> totals = new LinkedHashMap<>();
        for (String verdict : new String[] {"AGREE", "DISAGREE", "UNMATCHED", "SUGGEST", "NO SUGGESTION"}) {
            totals.put(verdict, 0);
        }

        try (PrintWriter csv = new PrintWriter(out, StandardCharsets.UTF_8)) {
            csv.println("name,used_by_mod,address_1_0_15_3,table_1_0_15_4,vt_accepted,vt_candidates,verdict");
            for (Map.Entry<String, Entry> e : before.entrySet()) {
                monitor.checkCancelled();
                String name = e.getKey();
                Address src = srcSpace.getAddress(e.getValue().address());
                Entry ported = after.get(name);
                boolean inTable = ported != null && !ported.commented();

                Address accepted = null;
                List<String> candidates = new ArrayList<>();
                boolean candidateIsPorted = false;
                for (VTAssociation a : session.getAssociationManager().getRelatedAssociationsBySourceAddress(src)) {
                    if (a.getType() != VTAssociationType.FUNCTION || !a.getSourceAddress().equals(src)) {
                        continue;
                    }
                    Address dst = a.getDestinationAddress();
                    if (a.getStatus() == VTAssociationStatus.ACCEPTED) {
                        accepted = dst;
                    }
                    if (inTable && dst.getOffset() == ported.address()) {
                        candidateIsPorted = true;
                    }
                    double best = 0;
                    String by = "";
                    for (VTMatch m : session.getMatches(a)) {
                        if (m.getSimilarityScore() != null && m.getSimilarityScore().getScore() >= best) {
                            best = m.getSimilarityScore().getScore();
                            by = m.getMatchSet().getProgramCorrelatorInfo().getName();
                        }
                    }
                    candidates.add(String.format("%s %s %.2f %s", dst, a.getStatus().getDisplayName(), best, by));
                }

                String verdict;
                if (inTable) {
                    if (accepted != null) {
                        verdict = accepted.getOffset() == ported.address() ? "AGREE" : "DISAGREE";
                    }
                    else {
                        verdict = candidateIsPorted ? "AGREE" : "UNMATCHED";
                    }
                }
                else {
                    verdict = accepted != null ? "SUGGEST" : "NO SUGGESTION";
                }
                totals.merge(verdict, 1, Integer::sum);

                String row = String.join(",", name, e.getValue().commented() ? "no" : "yes",
                    src.toString(), inTable ? Long.toHexString(ported.address()) : "",
                    accepted != null ? accepted.toString() : "", "\"" + String.join("; ", candidates) + "\"", verdict);
                csv.println(row);
                if (verdict.equals("DISAGREE")) {
                    println("DISAGREE " + name + ": table " + Long.toHexString(ported.address()) + ", session "
                        + accepted + " (" + String.join("; ", candidates) + ")");
                }
            }
        }

        println("Totals: " + totals + "; CSV: " + out);
    }
}
