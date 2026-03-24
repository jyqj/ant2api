//@category Analysis
//List refs to DAT_108aab940

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.symbol.Reference;
import ghidra.program.model.symbol.ReferenceManager;
import ghidra.program.model.symbol.Symbol;
import ghidra.program.model.symbol.SymbolTable;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound198RefsTypeAAB940 extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round198_refs_aab940.txt";
    private static final long TARGET = 0x108aab940L;
    @Override
    public void run() throws Exception {
        ReferenceManager rm = currentProgram.getReferenceManager();
        FunctionManager fm = currentProgram.getFunctionManager();
        SymbolTable st = currentProgram.getSymbolTable();
        Address a = toAddr(TARGET);
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        Symbol s = st.getPrimarySymbol(a);
        out.println("TARGET=" + a + " SYMBOL=" + (s == null ? "<none>" : s.getName(true)));
        for (Reference ref : rm.getReferencesTo(a)) {
            Function caller = fm.getFunctionContaining(ref.getFromAddress());
            out.println(ref.getFromAddress() + "\t" + ref.getReferenceType() + "\t" + (caller == null ? "<none>" : caller.getName(true)));
        }
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
