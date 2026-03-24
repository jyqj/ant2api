//@category Analysis
//Resolve selected type/itable addresses by xrefs and nearby reset functions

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

public class AGRound149ResolveStreamTypes extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round149_stream_types.txt";
    private static final long[] TARGETS = {
        0x108acfc80L,
        0x108b5ad00L,
        0x1080d1520L,
        0x1089bdda0L,
        0x10795a980L,
        0x10795a9c0L,
        0x10795aee0L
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

        out.println("=== DECOMPILE CALLERS ===");
        for (Function f : funcs) {
            long size = f.getBody().getNumAddresses();
            out.println("------------------------------------------------------------");
            out.println("FUNCTION=" + f.getName(true));
            out.println("ADDR=" + f.getEntryPoint());
            out.println("SIZE=" + size);
            if (size > 10000) {
                out.println("[SKIPPED: TOO LARGE]");
                continue;
            }
            DecompileResults res = decomp.decompileFunction(f, 120, monitor);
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
