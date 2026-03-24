//@category Analysis
// Focused decompilation for request-id interceptor and request-id helper chain.

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.symbol.SourceType;
import ghidra.program.model.symbol.Reference;
import ghidra.program.model.symbol.ReferenceIterator;
import ghidra.program.model.symbol.ReferenceManager;
import java.io.BufferedReader;
import java.io.FileReader;
import java.io.FileWriter;
import java.io.PrintWriter;
import java.util.ArrayList;
import java.util.Comparator;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

public class AGRound389RequestIdFocused extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round389_requestid_focused.txt";
    private static final String SYMBOLS_FILE = "/tmp/go_symbols.txt";
    private static final long[] TARGETS = {
        0x1010c0970L, // requestIDInterceptor.WrapUnary
        0x1010c0a00L, // requestIDInterceptor.WrapUnary.func1
        0x1010c0ae0L, // requestIDInterceptor.WrapStreamingClient
        0x1010c0b70L, // requestIDInterceptor.WrapStreamingClient.func1
        0x1010c0ca0L, // requestIDInterceptor.WrapStreamingHandler
        0x1010c0d30L, // requestIDInterceptor.WrapStreamingHandler.func1
        0x1010c0e10L, // RequestIDFromContext
        0x1014c8200L, // codeassistclient.getSessionID
        0x1014c89b0L, // getStreamingTextCompletion.func1
        0x1014c8ba0L, // getStreamingTextCompletion-range1
        0x1014ca6a0L, // processToolMessage
        0x1014caf70L  // buildToolConfig
    };

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        ReferenceManager rm = currentProgram.getReferenceManager();
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        Map<Long, String> symbols = loadSymbols();

        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            out.println("=== Request ID Focused Decompilation ===");
            out.println();
            for (long target : TARGETS) {
                Address addr = toAddr(target);
                Function func = fm.getFunctionAt(addr);
                if (func == null) {
                    disassemble(addr);
                    String desiredName = sanitize(symbols.getOrDefault(target, "FUN_" + Long.toHexString(target)));
                    try {
                        func = createFunction(addr, desiredName);
                        if (func != null) {
                            func.setName(desiredName, SourceType.ANALYSIS);
                        }
                    } catch (Exception e) {
                        func = fm.getFunctionAt(addr);
                    }
                }
                out.println("============================================================");
                out.println(String.format("ADDR=0x%x", target));
                if (func == null) {
                    out.println("FUNCTION=<none>");
                    out.println();
                    continue;
                }
                out.println("FUNCTION=" + func.getName(true));
                out.println("SIZE=" + func.getBody().getNumAddresses());

                List<String> callers = new ArrayList<>();
                ReferenceIterator refs = rm.getReferencesTo(addr);
                while (refs.hasNext()) {
                    Reference ref = refs.next();
                    Function caller = fm.getFunctionContaining(ref.getFromAddress());
                    if (caller != null) {
                        callers.add(String.format("0x%s\t%s\tfrom=%s",
                            caller.getEntryPoint().toString(),
                            caller.getName(true),
                            ref.getFromAddress().toString()));
                    }
                }
                callers.sort(Comparator.naturalOrder());
                out.println("-- CALLERS --");
                for (String line : callers) {
                    out.println(line);
                }

                out.println("-- CALLEES --");
                for (Function callee : func.getCalledFunctions(monitor)) {
                    out.println(String.format("0x%s\t%s", callee.getEntryPoint().toString(), callee.getName(true)));
                }

                out.println("-- DECOMPILE --");
                DecompileResults res = decomp.decompileFunction(func, 240, monitor);
                if (res.decompileCompleted() && res.getDecompiledFunction() != null) {
                    out.println(res.getDecompiledFunction().getC());
                } else {
                    out.println("[DECOMPILATION FAILED] " + res.getErrorMessage());
                }
                out.println();
            }
        }
        decomp.dispose();
        println("Wrote " + OUTPUT_FILE);
    }

    private Map<Long, String> loadSymbols() throws Exception {
        Map<Long, String> out = new HashMap<>();
        try (BufferedReader reader = new BufferedReader(new FileReader(SYMBOLS_FILE))) {
            String line;
            while ((line = reader.readLine()) != null) {
                String[] parts = line.split("\t", 2);
                if (parts.length != 2) {
                    continue;
                }
                long addr = Long.parseUnsignedLong(parts[0].replace("0x", ""), 16);
                out.put(addr, parts[1]);
            }
        }
        return out;
    }

    private String sanitize(String value) {
        return value.replace("/", "_")
            .replace("*", "ptr_")
            .replace("(", "_")
            .replace(")", "_")
            .replace("[", "_")
            .replace("]", "_")
            .replace("{", "_")
            .replace("}", "_")
            .replace(" ", "_")
            .replace(",", "_")
            .replace(";", "_")
            .replace("<", "_")
            .replace(">", "_");
    }
}
