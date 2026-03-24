//@category Analysis
//Trace pinned-guideline/pinned-context event handling and callers

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionIterator;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.listing.Instruction;
import ghidra.program.model.listing.Listing;
import ghidra.program.model.symbol.Reference;
import ghidra.program.model.symbol.ReferenceIterator;
import ghidra.program.model.symbol.ReferenceManager;
import java.io.FileWriter;
import java.io.PrintWriter;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;

public class AGRound143PinnedFlow extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round143_pinned_flow.txt";

    private static final long[] TARGET_ADDRS = {
        0x10151b420L, // NewContextModule
        0x1019970e0L, // setUpContextModule
        0x10086dff0L, // GetContextChangePinnedContext
        0x10086e020L, // GetContextChangePinnedGuideline
        0x10086ec40L, // GetScope
        0x10086ec60L, // GetPinnedScope
        0x10086ec90L, // GetMentionedScope
        0x10086eed0L, // GetGuideline
        0x100870430L, // PersistentState.GetPinnedGuideline
        0x100870450L  // PersistentState.GetPinnedContextScope
    };

    private static final String[] KEYWORDS = {
        "Pinned", "Guideline", "ContextScope",
        "NewContextModule", "setUpContextModule",
        "change_event", "context_module"
    };

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        ReferenceManager refman = currentProgram.getReferenceManager();
        Listing listing = currentProgram.getListing();
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);

        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));

        out.println("=== KEYWORD MATCHED FUNCTIONS (FILTERED) ===");
        FunctionIterator iter = fm.getFunctions(true);
        List<Function> matched = new ArrayList<>();
        while (iter.hasNext() && !monitor.isCancelled()) {
            Function func = iter.next();
            String name = func.getName(true);
            String lower = name.toLowerCase();
            boolean hit = false;
            for (String kw : KEYWORDS) {
                if (lower.contains(kw.toLowerCase())) {
                    hit = true;
                    break;
                }
            }
            if (hit && (lower.contains("jetski_language_server") || lower.contains("context_module"))) {
                matched.add(func);
            }
        }
        for (Function func : matched) {
            out.println(func.getEntryPoint() + "\t" + func.getName(true));
        }
        out.println();

        Set<Function> callers = new LinkedHashSet<>();
        for (long target : TARGET_ADDRS) {
            Address addr = toAddr(target);
            Function func = fm.getFunctionAt(addr);
            out.println("=== TARGET @ 0x" + Long.toHexString(target) + " ===");
            out.println("FUNCTION=" + (func == null ? "<no-func>" : func.getName(true)));
            ReferenceIterator refs = refman.getReferencesTo(addr);
            int count = 0;
            while (refs.hasNext()) {
                Reference ref = refs.next();
                count++;
                Address from = ref.getFromAddress();
                Function caller = fm.getFunctionContaining(from);
                Instruction ins = listing.getInstructionAt(from);
                out.println(from + " :: " + ref.getReferenceType() + " :: " +
                    (caller == null ? "<no-func>" : caller.getName(true)) + " :: " +
                    (ins == null ? "<no-ins>" : ins.toString()));
                if (caller != null) callers.add(caller);
            }
            out.println("ref_count=" + count);
            out.println();
        }

        out.println("=== DECOMPILE TARGETS ===\n");
        for (long target : TARGET_ADDRS) {
            Function func = fm.getFunctionAt(toAddr(target));
            out.println("------------------------------------------------------------");
            if (func == null) {
                out.println("NO FUNCTION @ 0x" + Long.toHexString(target));
                continue;
            }
            out.println("FUNCTION=" + func.getName(true));
            out.println("ADDR=" + func.getEntryPoint());
            DecompileResults result = decomp.decompileFunction(func, 180, monitor);
            if (result.decompileCompleted() && result.getDecompiledFunction() != null) {
                out.println(result.getDecompiledFunction().getC());
            } else {
                out.println("[DECOMPILATION FAILED]");
            }
            out.println();
        }

        out.println("=== DECOMPILE DIRECT CALLERS ===\n");
        for (Function func : callers) {
            if (monitor.isCancelled()) break;
            long size = func.getBody().getNumAddresses();
            if (size > 25000) {
                out.println("------------------------------------------------------------");
                out.println("CALLER=" + func.getName(true));
                out.println("ADDR=" + func.getEntryPoint());
                out.println("SIZE=" + size);
                out.println("[SKIPPED: TOO LARGE]");
                out.println();
                continue;
            }
            out.println("------------------------------------------------------------");
            out.println("CALLER=" + func.getName(true));
            out.println("ADDR=" + func.getEntryPoint());
            out.println("SIZE=" + size);
            DecompileResults result = decomp.decompileFunction(func, 180, monitor);
            if (result.decompileCompleted() && result.getDecompiledFunction() != null) {
                out.println(result.getDecompiledFunction().getC());
            } else {
                out.println("[DECOMPILATION FAILED]");
            }
            out.println();
        }

        out.close();
        decomp.dispose();
        println("Wrote " + OUTPUT_FILE);
    }
}
