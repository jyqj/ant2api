//@category Analysis
// Trace direct refs and callsites around BuildGenerateContentRequest step sink candidates.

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

public class AGRound393BuildReqStepSink extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round393_buildreq_step_sink.txt";

    private static final long[] TARGETS = {
        0x1014cb280L, // BuildGenerateContentRequest
        0x1014c8290L, // getStreamingTextCompletion
        0x1013eb6f0L, // prompt.GetTrajectoryReference
        0x1010865c0L, // GetLastParentStepIndex
        0x101086730L, // helper
        0x1010869b0L, // helper
        0x101086b40L, // helper
        0x1008b5300L, // CortexTrajectoryReference.GetStepIndex
        0x1008b7110L  // ChatStartMetadata.GetStartStepIndex
    };

    private static final long[] CALLSITES = {
        0x1014c8544L, // getStreamingTextCompletion -> BuildGenerateContentRequest
        0x1014cc2b4L  // StreamGenerateContent -> BuildGenerateContentRequest wrapper ref
    };

    @Override
    public void run() throws Exception {
        ReferenceManager refman = currentProgram.getReferenceManager();
        FunctionManager fm = currentProgram.getFunctionManager();
        Listing listing = currentProgram.getListing();

        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            out.println("=== Round 393: BuildGenerateContentRequest step sink trace ===");
            out.println();

            out.println("=== A. TARGET XREFS ===");
            for (long target : TARGETS) {
                Address addr = toAddr(target);
                out.println("------------------------------------------------------------");
                out.println("TARGET=0x" + Long.toHexString(target));
                Function func = fm.getFunctionAt(addr);
                out.println("FUNCTION=" + (func == null ? "<none>" : func.getName(true)));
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
                }
                out.println("ref_count=" + count);
                out.println();
            }

            out.println("=== B. CALLSITE WINDOWS ===");
            for (long callsite : CALLSITES) {
                Address addr = toAddr(callsite);
                Instruction ins = listing.getInstructionAt(addr);
                Function func = fm.getFunctionContaining(addr);
                out.println("------------------------------------------------------------");
                out.println("CALLSITE=0x" + Long.toHexString(callsite));
                out.println("FUNCTION=" + (func == null ? "<none>" : func.getName(true)));
                out.println("INS=" + (ins == null ? "<none>" : ins.toString()));
                if (ins != null) {
                    Instruction cur = ins;
                    for (int i = 0; i < 10 && cur.getPrevious() != null; i++) {
                        cur = cur.getPrevious();
                    }
                    int count = 0;
                    while (cur != null && count < 24) {
                        out.println(cur.getAddress() + "\t" + cur);
                        cur = cur.getNext();
                        count++;
                    }
                }
                out.println();
            }
        }
        println("Wrote " + OUTPUT_FILE);
    }
}
