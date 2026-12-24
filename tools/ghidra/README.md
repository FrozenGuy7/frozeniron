Ghidra scripts
===

For [Ghidra](https://ghidra-sre.org/) 12 (needs JDK 21 or newer; 12.2 was used with JDK 25). Game executables and
Ghidra projects stay out of the repository; only these scripts are committed.

| Script                        | What it does                                                                                       |
|-------------------------------|----------------------------------------------------------------------------------------------------|
| `HeadlessAnalysisOptions.java` | Pre-script: turns off "Create Address Tables", which runs out of memory on `mgsvtpp.exe`.          |
| `ImportDynamiteSymbols.java`   | Names the functions in the mod's address table and labels the byte patch sites, with a bookmark and comment each, and checks each patch's expected bytes. Detects 1.0.15.3 or 1.0.15.4 from the PE header. |
| `PackProgram.java`             | Packs an analyzed program into a `.gzf` file, to move it into another project without analyzing it again. |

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
1.0.15.4 as the destination. The `.gzf` files hold the game's code, so keep them out of the repository, like the
projects; once the import is done they can be deleted.

For checking a ported address table without Ghidra, see [tools/addressport](../addressport/README.md).
