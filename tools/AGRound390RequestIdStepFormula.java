//@category Analysis
// Focused decompilation for requestId.step progression candidates.

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.mem.Memory;
import ghidra.program.model.mem.MemoryBlock;
import ghidra.program.model.symbol.Reference;
import ghidra.program.model.symbol.ReferenceIterator;
import ghidra.program.model.symbol.ReferenceManager;
import ghidra.program.model.symbol.SourceType;

import java.io.BufferedReader;
import java.io.FileReader;
import java.io.FileWriter;
import java.io.PrintWriter;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.Comparator;
import java.util.HashMap;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;

public class AGRound390RequestIdStepFormula extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round390_requestid_step_formula.txt";
    private static final String SYMBOLS_FILE = "/tmp/go_symbols.txt";

    private static final long[] TARGETS = {
        0x1014cb280L, // BuildGenerateContentRequest
        0x1014ca6a0L, // processToolMessage
        0x1014c8290L, // getStreamingTextCompletion
        0x1014c89b0L, // getStreamingTextCompletion.func1
        0x1014c8ba0L, // getStreamingTextCompletion-range1
        0x1013eb6f0L, // prompt.GetTrajectoryReference
        0x1010865c0L, // utils.GetLastParentStepIndex
        0x101087590L, // utils.GetSnapshotStateAtStepIndex
        0x1012d6240L, // TrajectoryToChatMessagesToTokenLimitOrStepIndex
        0x1012d7c40L, // TrajectoryToChatMessagesToTokenLimitOrStepIndexSafe
        0x1012d7d00L, // TrajectoryToChatMessagesToTokenLimitOrStepIndexSafe.func1
        0x1012d7e50L, // TrajectoryToChatMessagesToTokenLimitOrStepIndexSafe.func1.1
        0x1008ae330L, // CortexPlanState.GetCurrentStepIndex
        0x1008b5300L, // CortexTrajectoryReference.GetStepIndex
        0x1008b7110L, // ChatStartMetadata.GetStartStepIndex
        0x1010c0970L, // requestIDInterceptor.WrapUnary
        0x1010c0a00L, // requestIDInterceptor.WrapUnary.func1
        0x1010c0ae0L, // requestIDInterceptor.WrapStreamingClient
        0x1010c0b70L, // requestIDInterceptor.WrapStreamingClient.func1
        0x1010c0ca0L, // requestIDInterceptor.WrapStreamingHandler
        0x1010c0d30L, // requestIDInterceptor.WrapStreamingHandler.func1
        0x1010c0e10L  // RequestIDFromContext
    };

    private static final String[] NEEDLES = {
        "current_step_index",
        "start_step_index",
        "planner_response",
        "group_tools_with_planner_response",
        "hide_planner_response_text",
        "require_full_planner_response"
    };

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        ReferenceManager rm = currentProgram.getReferenceManager();
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        Map<Long, String> symbols = loadSymbols();

        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            out.println("=== Round 390: requestId.step formula candidates ===");
            out.println();

            out.println("=== A. TARGET FUNCTIONS ===");
            out.println();
            for (long target : TARGETS) {
                dumpFunction(out, fm, rm, decomp, symbols, target);
            }

            out.println("=== B. STRING HITS AND XREFS ===");
            out.println();
            dumpStringHits(out, fm, rm);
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
        Set<String> callees = new LinkedHashSet<>();
        for (Function callee : func.getCalledFunctions(monitor)) {
            callees.add(String.format("0x%s\t%s", callee.getEntryPoint().toString(), callee.getName(true)));
        }
        for (String line : callees) {
            out.println(line);
        }

        out.println("-- DECOMPILE --");
        DecompileResults res = decomp.decompileFunction(func, 360, monitor);
        if (res.decompileCompleted() && res.getDecompiledFunction() != null) {
            out.println(res.getDecompiledFunction().getC());
        } else {
            out.println("[DECOMPILATION FAILED] " + res.getErrorMessage());
        }
        out.println();
    }

    private void dumpStringHits(PrintWriter out, FunctionManager fm, ReferenceManager rm) throws Exception {
        Memory mem = currentProgram.getMemory();
        for (String needleStr : NEEDLES) {
            byte[] needle = needleStr.getBytes(StandardCharsets.UTF_8);
            out.println("------------------------------------------------------------");
            out.println("STRING=" + needleStr);
            boolean foundAny = false;

            for (MemoryBlock block : mem.getBlocks()) {
                if (!block.isInitialized() || !block.isRead()) {
                    continue;
                }
                Address cur = block.getStart();
                while (cur != null && cur.compareTo(block.getEnd()) <= 0) {
                    Address hit = mem.findBytes(cur, block.getEnd(), needle, null, true, monitor);
                    if (hit == null) {
                        break;
                    }
                    foundAny = true;
                    out.println("HIT=" + hit + " BLOCK=" + block.getName());
                    out.println("XREFS:");
                    boolean hadRef = false;
                    ReferenceIterator refs = rm.getReferencesTo(hit);
                    while (refs.hasNext()) {
                        hadRef = true;
                        Reference ref = refs.next();
                        Function f = fm.getFunctionContaining(ref.getFromAddress());
                        out.println(String.format("  from=%s func=%s",
                                ref.getFromAddress(),
                                f == null ? "<none>" : f.getName(true)));
                    }
                    if (!hadRef) {
                        out.println("  <none>");
                    }

                    long from = Math.max(block.getStart().getOffset(), hit.getOffset() - 64);
                    long to = Math.min(block.getEnd().getOffset(), hit.getOffset() + 256);
                    byte[] buf = new byte[(int) (to - from + 1)];
                    mem.getBytes(toAddr(from), buf);
                    out.println("CONTEXT=");
                    out.println(toPrintable(buf));
                    out.println();

                    cur = hit.add(needle.length);
                }
            }

            if (!foundAny) {
                out.println("<no hits>");
            }
            out.println();
        }
    }

    private String toPrintable(byte[] buf) {
        StringBuilder sb = new StringBuilder();
        for (byte b : buf) {
            int c = b & 0xff;
            if (c == 9 || c == 10 || c == 13 || (c >= 32 && c < 127)) {
                sb.append((char) c);
            } else {
                sb.append('.');
            }
        }
        return sb.toString();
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
