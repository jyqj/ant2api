//@category Analysis
//Find callers for PersistentContextModuleState getters/helpers

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.listing.Instruction;
import ghidra.program.model.listing.Listing;
import ghidra.program.model.symbol.Reference;
import ghidra.program.model.symbol.ReferenceIterator;
import ghidra.program.model.symbol.ReferenceManager;
import ghidra.program.model.symbol.Symbol;
import ghidra.program.model.symbol.SymbolIterator;
import ghidra.program.model.symbol.SymbolTable;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound140PersistentStateCallers extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round140_persistent_state_callers.txt";
    private static final long[] TARGETS = {
        0x100870430L,
        0x100870450L,
        0x100870380L,
        0x100870270L
    };

    @Override
    public void run() throws Exception {
        ReferenceManager refman = currentProgram.getReferenceManager();
        FunctionManager fm = currentProgram.getFunctionManager();
        SymbolTable symtab = currentProgram.getSymbolTable();
        Listing listing = currentProgram.getListing();
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        for (long target : TARGETS) {
            Address addr = toAddr(target);
            out.println("===== TARGET 0x" + Long.toHexString(target) + " =====");
            SymbolIterator sit = symtab.getSymbolsAsIterator(addr);
            boolean any = false;
            while (sit.hasNext()) {
                any = true;
                Symbol sym = sit.next();
                out.println("symbol: " + sym.getName(true));
            }
            if (!any) out.println("symbol: <none>");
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
            out.println();
        }
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
