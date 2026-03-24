//@category Analysis
// List refs to MergeConfigs and decompile it plus small callers

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.listing.Instruction;
import ghidra.program.model.listing.Listing;
import ghidra.program.model.symbol.Reference;
import ghidra.program.model.symbol.ReferenceIterator;
import ghidra.program.model.symbol.ReferenceManager;
import java.io.FileWriter;
import java.io.PrintWriter;
import java.util.LinkedHashSet;
import java.util.Set;

public class AGRound346RefsAndDecompileMergeConfigs extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round346_mergeconfigs.txt";
    private static final long TARGET = 0x10118f720L;

    @Override
    public void run() throws Exception {
        ReferenceManager rm = currentProgram.getReferenceManager();
        FunctionManager fm = currentProgram.getFunctionManager();
        Listing listing = currentProgram.getListing();
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        Set<Function> callers = new LinkedHashSet<>();

        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            Function targetFunc = fm.getFunctionAt(toAddr(TARGET));
            out.println(String.format("TARGET=0x%x", TARGET));
            out.println("FUNCTION=" + (targetFunc == null ? "<none>" : targetFunc.getName(true)));
            out.println();

            out.println("=== REFS ===");
            ReferenceIterator refs = rm.getReferencesTo(toAddr(TARGET));
            while (refs.hasNext()) {
                Reference ref = refs.next();
                Address from = ref.getFromAddress();
                Function caller = fm.getFunctionContaining(from);
                Instruction ins = listing.getInstructionAt(from);
                out.println(from + "\t" + ref.getReferenceType() + "\t" +
                    (caller == null ? "<no-func>" : caller.getName(true)) + "\t" +
                    (ins == null ? "<no-ins>" : ins.toString()));
                if (caller != null) callers.add(caller);
            }

            if (targetFunc != null) {
                out.println("\n=== DECOMPILE TARGET ===");
                DecompileResults res = decomp.decompileFunction(targetFunc, 120, monitor);
                if (res.decompileCompleted() && res.getDecompiledFunction() != null) {
                    out.println(res.getDecompiledFunction().getC());
                } else {
                    out.println("[DECOMPILATION FAILED]");
                }
            }

            out.println("\n=== DECOMPILE SMALL CALLERS ===");
            for (Function caller : callers) {
                long size = caller.getBody().getNumAddresses();
                if (size > 1800) continue;
                out.println("------------------------------------------------------------");
                out.println("FUNCTION=" + caller.getName(true));
                out.println("ADDR=" + caller.getEntryPoint());
                out.println("SIZE=" + size);
                DecompileResults res = decomp.decompileFunction(caller, 90, monitor);
                if (res.decompileCompleted() && res.getDecompiledFunction() != null) {
                    out.println(res.getDecompiledFunction().getC());
                } else {
                    out.println("[DECOMPILATION FAILED]");
                }
            }
        }
        decomp.dispose();
        println("Wrote " + OUTPUT_FILE);
    }
}
