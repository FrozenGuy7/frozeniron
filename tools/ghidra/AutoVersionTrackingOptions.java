// Options for Ghidra's AutoVersionTrackingScript.java on mgsvtpp.exe: Ghidra's defaults, with the duplicate function
// step turned off. Run it just before that script, in the same analyzeHeadless call:
//   analyzeHeadless <project dir> <project> -process <destination program> -noanalysis -scriptPath tools/ghidra
//     -postScript AutoVersionTrackingOptions.java
//     -postScript AutoVersionTrackingScript.java <session folder> <session name> <source program>
//
// The duplicate function step pairs every function that has identical copies with every copy in the other version.
// From 1.0.15.3 to 1.0.15.4 that is 28.2 million pairs, which it adds to the session one at a time and then loads
// into memory to pick the right ones; after two hours it was still adding them. Without it, a function with identical
// copies is matched only if another step finds it.
//
// @category frozeniron
// @runtime Java

import ghidra.app.script.GhidraScript;
import ghidra.feature.vt.gui.util.VTOptionDefines;
import ghidra.features.base.values.GhidraValuesMap;

public class AutoVersionTrackingOptions extends GhidraScript {
    @Override
    protected void run() throws Exception {
        // AutoVersionTrackingScript.java reads every one of these, so all of them must be defined.
        GhidraValuesMap options = new GhidraValuesMap();
        options.defineBoolean(VTOptionDefines.CREATE_IMPLIED_MATCHES_OPTION_TEXT, true);
        options.defineBoolean(VTOptionDefines.RUN_EXACT_SYMBOL_OPTION_TEXT, true);
        options.defineBoolean(VTOptionDefines.RUN_EXACT_DATA_OPTION_TEXT, true);
        options.defineBoolean(VTOptionDefines.RUN_EXACT_FUNCTION_BYTES_OPTION_TEXT, true);
        options.defineBoolean(VTOptionDefines.RUN_EXACT_FUNCTION_INST_OPTION_TEXT, true);
        options.defineBoolean(VTOptionDefines.RUN_DUPE_FUNCTION_OPTION_TEXT, false);
        options.defineBoolean(VTOptionDefines.RUN_REF_CORRELATORS_OPTION_TEXT, true);
        options.defineInt(VTOptionDefines.DATA_CORRELATOR_MIN_LEN_OPTION_TEXT, 5);
        options.defineInt(VTOptionDefines.SYMBOL_CORRELATOR_MIN_LEN_OPTION_TEXT, 3);
        options.defineInt(VTOptionDefines.FUNCTION_CORRELATOR_MIN_LEN_OPTION_TEXT, 10);
        options.defineInt(VTOptionDefines.DUPE_FUNCTION_CORRELATOR_MIN_LEN_OPTION_TEXT, 10);
        options.defineBoolean(VTOptionDefines.APPLY_IMPLIED_MATCHES_OPTION_TEXT, true);
        options.defineInt(VTOptionDefines.MIN_VOTES_OPTION_TEXT, 2);
        options.defineInt(VTOptionDefines.MAX_CONFLICTS_OPTION_TEXT, 0);
        options.defineDouble(VTOptionDefines.REF_CORRELATOR_MIN_SCORE_OPTION_TEXT, 0.95);
        options.defineDouble(VTOptionDefines.REF_CORRELATOR_MIN_CONF_OPTION_TEXT, 10.0);

        state.addEnvironmentVar("autoVTOptionsMap", options);
        println("Auto Version Tracking options set: duplicate function step off, other steps at Ghidra's defaults");
    }
}
