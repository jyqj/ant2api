//@category Analysis
//Trace context_state-related save chain via proto.Marshal and proto_saver.DiskSaver.Save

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

public class AGRound142ContextStateSaveChain extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round142_context_state_save_chain.txt";
    private static final long PROTO_MARSHAL = 0x100460ce0L;
    private static final long DISK_SAVER_SAVE = 0x10199d780L;

    private static final String[] KEYWORDS = {
        "proto_saver",
        "DiskSaver",
        "PersistentContextModuleState",
        "PinnedGuideline",
        "PinnedContext",
        "context_state",
        "ContextModuleFromWorkspace",
        "workspace",
        "Save",
        "Marshal",
        "Unmarshal"
    };

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        ReferenceManager refman = currentProgram.getReferenceManager();
        Listing listing = currentProgram.getListing();
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);

        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));

        out.println("=== KEYWORD MATCHES ===");
        List<Function> matched = new ArrayList<>();
        FunctionIterator iter = fm.getFunctions(true);
        while (iter.hasNext() && !monitor.isCancelled()) {
            Function func = iter.next();
            String name = func.getName(true);
            String lower = name.toLowerCase();
            for (String keyword : KEYWORDS) {
                if (lower.contains(keyword.toLowerCase())) {
                    matched.add(func);
                    break;
                }
            }
        }
        for (Function func : matched) {
            out.println(func.getEntryPoint() + "\t" + func.getName(true));
        }
        out.println();

        Map<Long, String> targets = new LinkedHashMap<>();
        targets.put(PROTO_MARSHAL, "proto.Marshal");
        targets.put(DISK_SAVER_SAVE, "proto_saver.DiskSaver.Save");

        Set<Function> interestingCallers = new LinkedHashSet<>();
        for (Map.Entry<Long, String> entry : targets.entrySet()) {
            long target = entry.getKey();
            Address addr = toAddr(target);
            out.println("=== REFERENCES TO " + entry.getValue() + " @ 0x" + Long.toHexString(target) + " ===");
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
                if (caller != null) {
                    interestingCallers.add(caller);
                }
            }
            out.println("ref_count=" + count);
            out.println();
        }

        out.println("=== DECOMPILE TARGET FUNCTIONS ===\n");
        for (long target : targets.keySet()) {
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
        for (Function func : interestingCallers) {
            if (monitor.isCancelled()) break;
            out.println("------------------------------------------------------------");
            out.println("CALLER=" + func.getName(true));
            out.println("ADDR=" + func.getEntryPoint());
            out.println("SIZE=" + func.getBody().getNumAddresses());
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
