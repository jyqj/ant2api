//@category Analysis
// Narrow decompilation for requestId.step helper chain.

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.symbol.Reference;
import ghidra.program.model.symbol.ReferenceIterator;
import ghidra.program.model.symbol.ReferenceManager;
import ghidra.program.model.symbol.SourceType;

import java.io.BufferedReader;
import java.io.FileReader;
import java.io.FileWriter;
import java.io.PrintWriter;
import java.util.ArrayList;
import java.util.Comparator;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

public class AGRound391StepHelperChain extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round391_step_helper_chain.txt";
    private static final String SYMBOLS_FILE = "/tmp/go_symbols.txt";
    private static final long[] TARGETS = {
        0x101086420L, // local helper called by GetLastParentStepIndex
        0x1010865c0L, // utils.GetLastParentStepIndex
        0x101087590L, // utils.GetSnapshotStateAtStepIndex
        0x1010867d0L, // utils.GetLastChatStartMetadata
        0x101086ca0L, // utils.FilterTrajectorySteps
        0x1013eb6f0L, // prompt.GetTrajectoryReference
        0x1012d6240L, // TrajectoryToChatMessagesToTokenLimitOrStepIndex
        0x1012d7c40L, // TrajectoryToChatMessagesToTokenLimitOrStepIndexSafe
        0x1012d7d00L, // TrajectoryToChatMessagesToTokenLimitOrStepIndexSafe.func1
        0x1012d7e50L, // TrajectoryToChatMessagesToTokenLimitOrStepIndexSafe.func1.1
        0x1008ae330L, // CortexPlanState.GetCurrentStepIndex
        0x1008b7110L, // ChatStartMetadata.GetStartStepIndex
        0x1008b5300L, // CortexTrajectoryReference.GetStepIndex
        0x1014ca6a0L, // processToolMessage
        0x1014cb280L  // BuildGenerateContentRequest
    };

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        ReferenceManager rm = currentProgram.getReferenceManager();
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        Map<Long, String> symbols = loadSymbols();

        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            out.println("=== Round 391: step helper chain ===");
            out.println();
            for (long target : TARGETS) {
                dumpFunction(out, fm, rm, decomp, symbols, target);
            }
        }

        decomp.dispose();
        println("Wrote " + OUTPUT_FILE);
    }

    private void dumpFunction(PrintWriter out, FunctionManager fm, ReferenceManager rm,
                              DecompInterface decomp, Map<Long, String> symbols, long target)
            throws Exception {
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
            return;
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
