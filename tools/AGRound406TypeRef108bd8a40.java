//@category Analysis
// Inspect current refs for DAT_108bd8a40 candidate type.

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

public class AGRound406TypeRef108bd8a40 extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round406_typeref_108bd8a40.txt";
    private static final long TARGET = 0x108bd8a40L;

    @Override
    public void run() throws Exception {
        ReferenceManager refman = currentProgram.getReferenceManager();
        FunctionManager fm = currentProgram.getFunctionManager();
        Listing listing = currentProgram.getListing();
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        Set<Function> funcs = new LinkedHashSet<>();

        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            out.println(String.format("TARGET=0x%x", TARGET));
            ReferenceIterator refs = refman.getReferencesTo(toAddr(TARGET));
            while (refs.hasNext()) {
                Reference ref = refs.next();
                Address from = ref.getFromAddress();
                Function f = fm.getFunctionContaining(from);
                Instruction ins = listing.getInstructionAt(from);
                out.println(from + " :: " + ref.getReferenceType() + " :: " +
                    (f == null ? "<no-func>" : f.getName(true)) + " :: " +
                    (ins == null ? "<no-ins>" : ins.toString()));
                if (f != null) funcs.add(f);
            }
            out.println();
            for (Function f : funcs) {
                if (f.getBody().getNumAddresses() > 1200) continue;
                out.println("============================================================");
                out.println("FUNCTION=" + f.getName(true));
                out.println("ADDR=" + f.getEntryPoint());
                DecompileResults res = decomp.decompileFunction(f, 120, monitor);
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
}
