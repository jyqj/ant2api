//Apply Go symbols from file and decompile target functions
//@category Analysis

import ghidra.app.script.GhidraScript;
import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.program.model.listing.*;
import ghidra.program.model.address.*;
import ghidra.program.model.symbol.*;
import java.io.*;
import java.util.*;

public class AGApplyAndDecompile extends GhidraScript {

    private static final String SYMBOLS_FILE = "/tmp/go_symbols.txt";
    private static final String OUTPUT = "/tmp/ghidra_decompiled_targets.txt";

    private static final long[] TARGET_ADDRS = {
        0x100a39880L, // metadata_provider.Initialize
        0x100a39930L, // metadata_provider.Initialize.func1
        0x100a399f0L, // metadata_provider.updateMetadata
        0x100a39b90L, // metadata_provider.GetMetadata
        0x100a39d30L, // metadata_provider.SafeGetMetadata
        0x1014e9840L, // codeassistclient.BuildGenerateContentRequest
        0x1014eefd0L, // codeassistclient.setHeaders
        0x1014ef230L, // codeassistclient.postCodeAssistBackendRequest
        0x1014f05f0L, // codeassistclient.buildClientMetadata
        0x1014efd20L, // codeassistclient.recordCodeAssistMetrics
        0x1014eee10L, // codeassistclient.constructCodeAssistEndpointWithParams
        0x1014eed40L, // codeassistclient.constructCodeAssistEndpoint
        0x1014e2600L, // codeassistclient.onTokenChanged
        0x1014e26a0L, // codeassistclient.GetOAuthToken
        0x1014e2230L, // codeassistclient.NewCodeAssistClient
        0x1014e1410L, // ProductCodeAssistClientAuthProvider.SetHTTPHeaders
        0x1014e17e0L, // StandaloneCodeAssistClientAuthProvider.SetHTTPHeaders
        0x1014e1c80L, // CLICodeAssistClientAuthProvider.SetHTTPHeaders
        0x1014ef920L, // codeassistclient.getCodeAssistBackendRequest
        0x1014f5a00L, // codeassistclient.fetchLoadCodeAssistResponse
    };

    @Override
    public void run() throws Exception {
        AddressSpace space = currentProgram.getAddressFactory().getDefaultAddressSpace();
        FunctionManager fm = currentProgram.getFunctionManager();

        // Step 1: Apply symbol names from file
        println("Loading symbols from " + SYMBOLS_FILE);
        Map<Long, String> symbols = new LinkedHashMap<>();
        BufferedReader reader = new BufferedReader(new FileReader(SYMBOLS_FILE));
        String line;
        while ((line = reader.readLine()) != null) {
            String[] parts = line.split("\t", 2);
            if (parts.length == 2) {
                long addr = Long.parseUnsignedLong(parts[0].replace("0x", ""), 16);
                symbols.put(addr, parts[1]);
            }
        }
        reader.close();
        println("Loaded " + symbols.size() + " symbols");

        int applied = 0;
        int tid = currentProgram.startTransaction("Apply Go symbols");
        try {
            for (Map.Entry<Long, String> entry : symbols.entrySet()) {
                if (monitor.isCancelled()) break;
                Address addr = space.getAddress(entry.getKey());
                Function func = fm.getFunctionAt(addr);
                if (func != null && func.getName().startsWith("FUN_")) {
                    String safeName = entry.getValue()
                        .replace("/", "_").replace("*", "ptr_")
                        .replace("(", "_").replace(")", "_")
                        .replace("[", "_").replace("]", "_")
                        .replace("{", "_").replace("}", "_")
                        .replace(" ", "_").replace(",", "_")
                        .replace(";", "_").replace("<", "_")
                        .replace(">", "_");
                    if (safeName.length() > 200) {
                        safeName = safeName.substring(0, 200);
                    }
                    try {
                        func.setName(safeName, SourceType.ANALYSIS);
                        applied++;
                    } catch (Exception e) {
                        try {
                            func.setName(safeName + "__" + Long.toHexString(entry.getKey()), SourceType.ANALYSIS);
                            applied++;
                        } catch (Exception e2) {}
                    }
                }
            }
        } finally {
            currentProgram.endTransaction(tid, true);
        }
        println("Applied " + applied + " symbol names");

        // Step 2: Decompile target functions
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT));
        out.println("=== Antigravity Ghidra Decompilation Results ===");
        out.println("=== " + new java.util.Date() + " ===\n");

        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);

        int decompiled = 0;
        for (long targetAddr : TARGET_ADDRS) {
            if (monitor.isCancelled()) break;
            Address addr = space.getAddress(targetAddr);
            Function func = fm.getFunctionAt(addr);

            String symName = symbols.getOrDefault(targetAddr, "unknown");

            out.println("============================================================");
            if (func == null) {
                out.println("NO FUNCTION at 0x" + Long.toHexString(targetAddr) + " (" + symName + ")");
                out.println("============================================================\n");
                continue;
            }

            long size = func.getBody().getNumAddresses();
            out.println("Function: " + func.getName());
            out.println("GoName:   " + symName);
            out.println("Address:  0x" + Long.toHexString(targetAddr));
            out.println("Size:     " + size + " bytes");
            out.println("============================================================");

            DecompileResults result = decomp.decompileFunction(func, 600, monitor);
            if (result.decompileCompleted()) {
                out.println(result.getDecompiledFunction().getC());
            } else {
                out.println("[DECOMPILATION FAILED: " + result.getErrorMessage() + "]");
            }
            out.println();
            decompiled++;
            println("Decompiled " + decompiled + ": " + symName);
        }

        out.println("\n=== DONE: " + decompiled + " functions ===");
        out.close();
        decomp.dispose();
        println("Output: " + OUTPUT);
    }
}
