//@category Analysis
//Find references to context_state string literal and containing functions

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

public class AGRound141ContextStateStringRefs extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round141_context_state_refs.txt";
    private static final long TARGET = 0x10200d87eL;

    @Override
    public void run() throws Exception {
        ReferenceManager refman = currentProgram.getReferenceManager();
        FunctionManager fm = currentProgram.getFunctionManager();
        Listing listing = currentProgram.getListing();
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        Address addr = toAddr(TARGET);
        out.println("TARGET=" + addr);
        ReferenceIterator refs = refman.getReferencesTo(addr);
        int count = 0;
        while (refs.hasNext()) {
            Reference ref = refs.next();
            count++;
            Address from = ref.getFromAddress();
            Function func = fm.getFunctionContaining(from);
            Instruction ins = listing.getInstructionAt(from);
            out.println("REF " + from + " :: " + ref.getReferenceType() + " :: " + (func == null ? "<no-func>" : func.getName(true)) + " :: " + (ins == null ? "<no-ins>" : ins.toString()));
        }
        out.println("ref_count=" + count);
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
