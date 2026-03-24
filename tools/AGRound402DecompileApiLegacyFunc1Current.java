//@category Analysis
// Decompile current ApiServerClient.GetChatMessageAsStreamingChatCompletionLegacy func1 chain.

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.symbol.SourceType;

import java.io.BufferedReader;
import java.io.FileReader;
import java.io.FileWriter;
import java.io.PrintWriter;
import java.util.HashMap;
import java.util.Map;

public class AGRound402DecompileApiLegacyFunc1Current extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round402_api_legacy_func1_current.txt";
    private static final String SYMBOLS_FILE = "/tmp/go_symbols.txt";
    private static final long[] TARGETS = {
        0x10192a660L, // ApiServerClient.GetChatMessageAsStreamingChatCompletionLegacy.func1
        0x10192b070L, // func1.4
        0x10192b290L, // func1.2
        0x10192b360L, // func1.1
        0x1019299c0L, // ApiServerClient.GetChatMessage
        0x10192c060L  // ApiServerClient.GetChatMessageLocal
    };

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        Map<Long, String> symbols = loadSymbols();

        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            for (long target : TARGETS) {
                out.println("============================================================");
                out.println(String.format("TARGET=0x%x", target));
                Function f = ensureFunction(fm, symbols, target);
                out.println("FUNCTION=" + (f == null ? "<none>" : f.getName(true)));
                if (f == null) continue;
                out.println("SIZE=" + f.getBody().getNumAddresses());
                DecompileResults res = decomp.decompileFunction(f, 240, monitor);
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

    private Function ensureFunction(FunctionManager fm, Map<Long, String> symbols, long target) throws Exception {
        Address addr = toAddr(target);
        Function f = fm.getFunctionAt(addr);
        if (f != null) return f;
        disassemble(addr);
        String desiredName = sanitize(symbols.getOrDefault(target, "FUN_" + Long.toHexString(target)));
        try {
            f = createFunction(addr, desiredName);
            if (f != null) f.setName(desiredName, SourceType.ANALYSIS);
        } catch (Exception e) {
            f = fm.getFunctionAt(addr);
        }
        return f;
    }

    private Map<Long, String> loadSymbols() throws Exception {
        Map<Long, String> out = new HashMap<>();
        try (BufferedReader reader = new BufferedReader(new FileReader(SYMBOLS_FILE))) {
            String line;
            while ((line = reader.readLine()) != null) {
                String[] parts = line.split("\t", 2);
                if (parts.length != 2) continue;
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
