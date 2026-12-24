Ghidra scripts
===

For [Ghidra](https://ghidra-sre.org/) 12 (needs JDK 21 or newer; 12.2 was used with JDK 25). Game executables and
Ghidra projects stay out of the repository; only these scripts are committed.

| Script                        | What it does                                                                                       |
|-------------------------------|----------------------------------------------------------------------------------------------------|
| `HeadlessAnalysisOptions.java` | Pre-script: turns off "Create Address Tables", which runs out of memory on `mgsvtpp.exe`.          |
| `ImportDynamiteSymbols.java`   | Names the functions in the mod's address table and labels the byte patch sites, with a bookmark and comment each, and checks each patch's expected bytes. Detects 1.0.15.3 or 1.0.15.4 from the PE header. |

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

For checking a ported address table without Ghidra, see [tools/addressport](../addressport/README.md).
