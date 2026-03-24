//@category Analysis
//Resolve request_id related caller functions and decompile focused targets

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

public class AGRound148RequestIdCallers extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round148_request_id_callers.txt";
    private static final long[] TARGETS = {
        0x1014e6850L, // getStreamingTextCompletion
        0x1014e7160L, // getStreamingTextCompletion-range1
        0x1014eb5a0L, // StreamGenerateContent
        0x1014ed970L  // GetImageGeneration
    };
    private static final long[] CALL_SITES = {
        0x1014e5b38L,
        0x1014eb11cL
    };

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        Listing listing = currentProgram.getListing();
        ReferenceManager refman = currentProgram.getReferenceManager();
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));

        out.println("=== TARGET XREFS ===");
        Set<Function> funcs = new LinkedHashSet<>();
        for (long target : TARGETS) {
            Function f = fm.getFunctionAt(toAddr(target));
            out.println("------------------------------------------------------------");
            out.println("TARGET=0x" + Long.toHexString(target));
            out.println("FUNCTION=" + (f == null ? "<none>" : f.getName(true)));
            if (f != null) funcs.add(f);
            ReferenceIterator refs = refman.getReferencesTo(toAddr(target));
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
                if (caller != null) funcs.add(caller);
            }
            out.println("ref_count=" + count);
        }

        out.println();
        out.println("=== CALL SITE CONTAINING FUNCS ===");
        for (long addr : CALL_SITES) {
            Function f = fm.getFunctionContaining(toAddr(addr));
            out.println("------------------------------------------------------------");
            out.println("CALLSITE=0x" + Long.toHexString(addr));
            out.println("FUNCTION=" + (f == null ? "<none>" : f.getName(true)));
            if (f != null) {
                out.println("ENTRY=" + f.getEntryPoint());
                out.println("SIZE=" + f.getBody().getNumAddresses());
                funcs.add(f);
            }
            Instruction ins = listing.getInstructionAt(toAddr(addr));
            out.println("INS=" + (ins == null ? "<none>" : ins.toString()));
        }

        out.println();
        out.println("=== DECOMPILE ===");
        for (Function f : funcs) {
            if (monitor.isCancelled()) break;
            out.println("------------------------------------------------------------");
            out.println("FUNCTION=" + f.getName(true));
            out.println("ADDR=" + f.getEntryPoint());
            out.println("SIZE=" + f.getBody().getNumAddresses());
            long size = f.getBody().getNumAddresses();
            if (size > 12000) {
                out.println("[SKIPPED: TOO LARGE]");
                continue;
            }
            DecompileResults res = decomp.decompileFunction(f, 180, monitor);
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
