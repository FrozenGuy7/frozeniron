Ghidra scripts
===

For [Ghidra](https://ghidra-sre.org/) 12 (needs JDK 21 or newer; 12.2 was used with JDK 25). Game executables and
Ghidra projects stay out of the repository; only these scripts are committed.

| Script                        | What it does                                                                                       |
|-------------------------------|----------------------------------------------------------------------------------------------------|
| `HeadlessAnalysisOptions.java` | Pre-script: turns off "Create Address Tables", which runs out of memory on `mgsvtpp.exe`.          |
| `ImportDynamiteSymbols.java`   | Names the functions in the mod's address table and labels the byte patch sites, with a bookmark and comment each, and checks each patch's expected bytes. Detects 1.0.15.3 or 1.0.15.4 from the PE header. |
| `PackProgram.java`             | Packs an analyzed program into a `.gzf` file, to move it into another project without analyzing it again. |
| `AutoVersionTrackingOptions.java` | Options for Ghidra's `AutoVersionTrackingScript.java`: its defaults, with the duplicate function step off, which doesn't finish on `mgsvtpp.exe`. |
| `CheckPortWithVersionTracking.java` | Compares the 1.0.15.4 address table with a Version Tracking session from 1.0.15.3, and suggests 1.0.15.4 addresses for functions the table lacks. |

### Analyze an executable

Plan for several hours per executable and give Ghidra 12-14 GB of heap. Set `JAVA_HOME` in the same shell; Ghidra's
own JDK setting isn't enough for the headless launcher.

```bat
set JAVA_HOME=C:\path\to\jdk-25
set GHIDRA_HEADLESS_MAXMEM=14G
<ghidra>\support\analyzeHeadless.bat C:\re mgsvtpp_1_0_15_3 -import mgsvtpp_1.0.15.3.exe ^
    -scriptPath <repo>\tools\ghidra -preScript HeadlessAnalysisOptions.java
```

### Name the mod's symbols

On an analyzed program (`-noanalysis` keeps Ghidra from analyzing it again), or on a fresh import, where the script
creates the functions it needs:

```bat
<ghidra>\support\analyzeHeadless.bat C:\re mgsvtpp_1_0_15_3 -process mgsvtpp_1.0.15.3.exe -noanalysis ^
    -scriptPath <repo>\tools\ghidra -postScript ImportDynamiteSymbols.java <repo>\hook\src
```

In the GUI, run it from the Script Manager (category frozeniron) and pick `hook\src`. It prints how many functions it
named and patch sites it labeled, and a `PROBLEM:` line for each address outside the program or patch whose bytes
don't match. Results on the current tables: 1.0.15.3, 332 functions (202 used, 130 commented out) and 26 patch
sites; 1.0.15.4, 201 functions and 26 patch sites; no mismatches. On 1.0.15.4 one `PROBLEM:` line is expected:
`CommandPost2ImplGetMaxCpCount` is commented out in that table because its 1.0.15.3 address already pointed at
padding, so no function can be created there. Auto-analysis of 1.0.15.4 took about 80 minutes.

### Both programs in one project

Version Tracking compares two programs in the same project. Analyze each executable in its own project first, so a
failed run can't damage the other, then pack both and import them into one project. `-readOnly` leaves the source
projects as they were, and nothing is analyzed again: packing took under a minute per program, the import 17 seconds.

```bat
<ghidra>\support\analyzeHeadless.bat C:\re mgsvtpp_1_0_15_3 -process mgsvtpp_1.0.15.3.exe -noanalysis -readOnly ^
    -scriptPath <repo>\tools\ghidra -postScript PackProgram.java C:\re\gzf\mgsvtpp_1.0.15.3.gzf
<ghidra>\support\analyzeHeadless.bat C:\re mgsvtpp_1_0_15_4 -process mgsvtpp_1.0.15.4.exe -noanalysis -readOnly ^
    -scriptPath <repo>\tools\ghidra -postScript PackProgram.java C:\re\gzf\mgsvtpp_1.0.15.4.gzf
<ghidra>\support\analyzeHeadless.bat C:\re mgsvtpp -import C:\re\gzf\mgsvtpp_1.0.15.3.gzf ^
    C:\re\gzf\mgsvtpp_1.0.15.4.gzf -noanalysis
```

The project `mgsvtpp` then holds `mgsvtpp_1.0.15.3` and `mgsvtpp_1.0.15.4`, with their analysis, names and bookmarks.
Open it in the GUI, start Tools > Run Tool > Version Tracking, and create a session with 1.0.15.3 as the source and
1.0.15.4 as the destination, or run it headless as below. The `.gzf` files hold the game's code, so keep them out of
the repository, like the projects; once the import is done they can be deleted.

### Match the two versions

Ghidra's `AutoVersionTrackingScript.java` matches the functions and data of 1.0.15.3 to those of 1.0.15.4 and saves
the result as a session in the project. Run it on the destination program, with `AutoVersionTrackingOptions.java` just
before it:

```bat
<ghidra>\support\analyzeHeadless.bat C:\re mgsvtpp -process mgsvtpp_1.0.15.4 -noanalysis ^
    -scriptPath <repo>\tools\ghidra -postScript AutoVersionTrackingOptions.java ^
    -postScript AutoVersionTrackingScript.java / vt_1.0.15.3_to_1.0.15.4 /mgsvtpp_1.0.15.3
```

With those options it took 12.5 minutes with 14 GB of heap, and accepted 48,509 function matches and 35,267 data
matches. Without them, the duplicate function step was still running after two hours (the options script's header
says why). Besides the session, it copies names and signatures from 1.0.15.3 onto the matched 1.0.15.4 functions and
saves that program; the per-version projects aren't touched. It ends with "some apply markup errors": those are
signatures it didn't copy because the number of parameters differs (35 of them). The session name must be new, as the
script refuses an existing one.

### Check the ported address table

```bat
<ghidra>\support\analyzeHeadless.bat C:\re mgsvtpp -process mgsvtpp_1.0.15.4 -noanalysis -readOnly ^
    -scriptPath <repo>\tools\ghidra -postScript CheckPortWithVersionTracking.java <repo>\hook\src ^
    /vt_1.0.15.3_to_1.0.15.4 C:\re\vt_check.csv
```

It takes a few seconds. For each function in the 1.0.15.3 table, commented-out ones included, it gives one of the
verdicts listed in its header, and writes them to the CSV with the session's candidates. Results on the current tables
(331 names; `lua_toboolean` is listed twice in the 1.0.15.3 table): all 201 functions in the 1.0.15.4 table agree with
an accepted match, with no disagreements and none unmatched. Of the other 130, which the 1.0.15.4 table lacks or
comments out, it suggests a 1.0.15.4 address for 111 and has none for 19, one of which is
`CommandPost2ImplGetMaxCpCount` (see above).

For checking a ported address table without Ghidra, see [tools/addressport](../addressport/README.md).
