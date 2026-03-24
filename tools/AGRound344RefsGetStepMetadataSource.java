//@category Analysis
// List refs to CortexStepMetadata.GetSource and decompile small callers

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

public class AGRound344RefsGetStepMetadataSource extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round344_refs_getsource.txt";
    private static final long TARGET = 0x1008a9a90L;

    @Override
    public void run() throws Exception {
        ReferenceManager rm = currentProgram.getReferenceManager();
        FunctionManager fm = currentProgram.getFunctionManager();
        Listing listing = currentProgram.getListing();
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        Set<Function> funcs = new LinkedHashSet<>();

        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            Address addr = toAddr(TARGET);
            out.println(String.format("TARGET=0x%x %s", TARGET, addr));
            ReferenceIterator refs = rm.getReferencesTo(addr);
            while (refs.hasNext()) {
                Reference ref = refs.next();
                Function f = fm.getFunctionContaining(ref.getFromAddress());
                Instruction ins = listing.getInstructionAt(ref.getFromAddress());
                out.println(ref.getFromAddress() + "\t" + ref.getReferenceType() + "\t" +
                    (f == null ? "<no-func>" : f.getName(true)) + "\t" +
                    (ins == null ? "<no-ins>" : ins.toString()));
                if (f != null) funcs.add(f);
            }
            out.println("\n=== DECOMPILE SMALL CALLERS ===");
            for (Function f : funcs) {
                long size = f.getBody().getNumAddresses();
                if (size > 1400) continue;
                out.println("------------------------------------------------------------");
                out.println("FUNCTION=" + f.getName(true));
                out.println("ADDR=" + f.getEntryPoint());
                out.println("SIZE=" + size);
                DecompileResults res = decomp.decompileFunction(f, 90, monitor);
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
