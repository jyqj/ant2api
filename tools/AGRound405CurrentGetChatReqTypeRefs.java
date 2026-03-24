//@category Analysis
// Current xrefs for GetChatMessageRequest runtime type.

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

public class AGRound405CurrentGetChatReqTypeRefs extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round405_getchatreq_typerefs.txt";
    private static final long TARGET = 0x108bd93c0L;

    @Override
    public void run() throws Exception {
        ReferenceManager refman = currentProgram.getReferenceManager();
        FunctionManager fm = currentProgram.getFunctionManager();
        Listing listing = currentProgram.getListing();
        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            out.println(String.format("TARGET=0x%x", TARGET));
            ReferenceIterator refs = refman.getReferencesTo(toAddr(TARGET));
            while (refs.hasNext()) {
                Reference ref = refs.next();
                Function f = fm.getFunctionContaining(ref.getFromAddress());
                Instruction ins = listing.getInstructionAt(ref.getFromAddress());
                out.println(ref.getFromAddress() + " :: " + ref.getReferenceType() + " :: " +
                    (f == null ? "<no-func>" : f.getName(true)) + " :: " +
                    (ins == null ? "<no-ins>" : ins.toString()));
            }
        }
        println("Wrote " + OUTPUT_FILE);
    }
}
