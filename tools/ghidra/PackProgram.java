// Packs the current program into a .gzf file, analysis and names included, to move it into another project. Version
// Tracking needs both programs in one project, and moving a packed program takes minutes where analysis takes hours.
// Import the .gzf with: analyzeHeadless <project dir> <project> -import <file.gzf> -noanalysis
//
// GUI: run from the Script Manager and pick the output file.
// Headless: analyzeHeadless <project dir> <project> -process <program> -noanalysis -readOnly
//           -postScript PackProgram.java <output .gzf>
//
// Packs the saved version; an existing output file is left alone.
//
// @category frozeniron
// @runtime Java

import java.io.File;

import ghidra.app.script.GhidraScript;

public class PackProgram extends GhidraScript {

    @Override
    protected void run() throws Exception {
        String[] args = getScriptArgs();
        File out = args.length > 0 ? new File(args[0]) : askFile("Pack " + currentProgram.getName() + " to", "Pack");

        if (out.exists()) {
            printerr("PROBLEM: " + out + " already exists; delete it first");
            return;
        }
        File dir = out.getAbsoluteFile().getParentFile();
        if (dir != null && !dir.isDirectory() && !dir.mkdirs()) {
            printerr("PROBLEM: can't create " + dir);
            return;
        }

        currentProgram.getDomainFile().packFile(out, monitor);
        println(String.format("Packed %s to %s (%d MB)", currentProgram.getName(), out, out.length() >> 20));
    }
}
