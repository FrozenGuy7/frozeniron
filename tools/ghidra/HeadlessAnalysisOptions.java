// Analysis options for mgsvtpp.exe. Use as a pre-script with analyzeHeadless:
//   analyzeHeadless <project dir> <project> -import mgsvtpp.exe -scriptPath tools/ghidra -preScript HeadlessAnalysisOptions.java
//
// The exe is about 230 MB with large, fragmented protected sections. "Create Address Tables" runs out of a
// 12 GB heap on it (1.0.15.3), and the address port doesn't need it.
//
// @category frozeniron
// @runtime Java

import ghidra.app.script.GhidraScript;

public class HeadlessAnalysisOptions extends GhidraScript {
    @Override
    protected void run() throws Exception {
        setAnalysisOption(currentProgram, "Create Address Tables", "false");
        println("Disabled: Create Address Tables");
    }
}
