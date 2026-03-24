//Decompile target functions for Antigravity reverse engineering
//@category Analysis
//@description Decompile metadata_provider and codeassistclient functions

import ghidra.app.script.GhidraScript;
import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionIterator;
import ghidra.program.model.listing.FunctionManager;
import java.io.FileWriter;
import java.io.PrintWriter;
import java.util.*;

public class DecompileTargets extends GhidraScript {

    private static final String OUTPUT_FILE = "/tmp/ghidra_decompiled_targets.txt";

    private static final String[] PARTIAL_MATCHES = {
        "metadata_provider",
        "buildclientmetadata",
        "setheaders",
        "buildgeneratecontentrequest",
        "device_fingerprint",
        "devicefingerprint",
        "fingerprint",
        "postcodeassistbackend",
        "sendstreamrequest",
        "getoauth2config",
        "updatemetadata",
        "getmetadata",
        "safegetmetadata",
        "newmetadataprovider",
        "setupmetadataprovider",
        "codeassistclient",
        "clientmetadata",
    };

    @Override
    public void run() throws Exception {
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);

        FunctionManager fm = currentProgram.getFunctionManager();
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));

        out.println("================================================================================");
        out.println("Antigravity language_server Ghidra Decompilation Results");
        out.println("================================================================================");
        out.println();

        List<Function> matchedFuncs = new ArrayList<>();
        List<String> allRelatedNames = new ArrayList<>();

        FunctionIterator iter = fm.getFunctions(true);
        while (iter.hasNext() && !monitor.isCancelled()) {
            Function func = iter.next();
            String name = func.getName(true).toLowerCase();
            for (String partial : PARTIAL_MATCHES) {
                if (name.contains(partial)) {
                    matchedFuncs.add(func);
                    break;
                }
            }
        }

        out.println("Found " + matchedFuncs.size() + " matching functions\n");
        println("Found " + matchedFuncs.size() + " matching functions");

        out.println("--- FUNCTION LISTING ---\n");
        for (Function func : matchedFuncs) {
            out.println("  " + func.getName(true) + " @ " + func.getEntryPoint() +
                        " (" + func.getBody().getNumAddresses() + " bytes)");
        }
        out.println();

        out.println("--- DECOMPILATION ---\n");
        int count = 0;
        for (Function func : matchedFuncs) {
            if (monitor.isCancelled()) break;

            long size = func.getBody().getNumAddresses();
            String fullName = func.getName(true);

            if (size > 100000) {
                out.println("SKIP (too large: " + size + " bytes): " + fullName);
                out.println();
                continue;
            }

            out.println("------------------------------------------------------------");
            out.println("Function: " + fullName);
            out.println("Address:  " + func.getEntryPoint());
            out.println("Size:     " + size + " bytes");
            out.println("------------------------------------------------------------");

            DecompileResults result = decomp.decompileFunction(func, 120, monitor);
            if (result.decompileCompleted()) {
                out.println(result.getDecompiledFunction().getC());
            } else {
                out.println("[DECOMPILATION FAILED: " + result.getErrorMessage() + "]");
            }
            out.println();

            count++;
            if (count % 10 == 0) {
                println("Decompiled " + count + "/" + matchedFuncs.size());
            }
        }

        out.println("\n=== DONE: Decompiled " + count + " functions ===");
        out.close();
        decomp.dispose();

        println("Done! Output: " + OUTPUT_FILE);
        println("Total decompiled: " + count);
    }
}
