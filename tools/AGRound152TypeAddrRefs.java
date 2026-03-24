//@category Analysis
//Find refs/callers for selected concrete/interface type addresses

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

public class AGRound152TypeAddrRefs extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round152_type_refs.txt";
    private static final long[] TARGETS = {
        0x1084c3d60L,
        0x107f0a860L,
        0x107f0a920L,
        0x107f0aca0L,
        0x1084c4260L,
        0x108087160L,
        0x1084c34e0L,
        0x1080b76e0L
    };

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        Listing listing = currentProgram.getListing();
        ReferenceManager refman = currentProgram.getReferenceManager();
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        Set<Function> funcs = new LinkedHashSet<>();

        for (long target : TARGETS) {
            out.println("============================================================");
            out.println("TARGET=0x" + Long.toHexString(target));
            ReferenceIterator refs = refman.getReferencesTo(toAddr(target));
            int count = 0;
            while (refs.hasNext()) {
                Reference ref = refs.next();
                count++;
                Address from = ref.getFromAddress();
                Function f = fm.getFunctionContaining(from);
                Instruction ins = listing.getInstructionAt(from);
                out.println(from + " :: " + ref.getReferenceType() + " :: " +
                    (f == null ? "<no-func>" : f.getName(true)) + " :: " +
                    (ins == null ? "<no-ins>" : ins.toString()));
                if (f != null) funcs.add(f);
            }
            out.println("ref_count=" + count);
            out.println();
        }

        out.println("=== DECOMPILE SMALL CALLERS ===");
        for (Function f : funcs) {
            long size = f.getBody().getNumAddresses();
            if (size > 800) continue;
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
            out.println();
        }
        out.close();
        decomp.dispose();
        println("Wrote " + OUTPUT_FILE);
    }
}
