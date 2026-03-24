//@category Analysis
//List refs to specific global map addresses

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

public class AGRound177DataRefsMaps extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round177_datarefs_maps.txt";
    private static final long[] TARGETS = {0x108eb3eb8L, 0x108eb3ec0L, 0x108eb3ec8L, 0x108eb3ed0L};
    @Override
    public void run() throws Exception {
        ReferenceManager rm = currentProgram.getReferenceManager();
        FunctionManager fm = currentProgram.getFunctionManager();
        SymbolTable st = currentProgram.getSymbolTable();
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        for (long t : TARGETS) {
            Address addr = toAddr(t);
            Symbol s = st.getPrimarySymbol(addr);
            out.println("============================================================");
            out.println("ADDR=" + addr + " SYMBOL=" + (s == null ? "<none>" : s.getName(true)));
            for (Reference ref : rm.getReferencesTo(addr)) {
                Function caller = fm.getFunctionContaining(ref.getFromAddress());
                out.println(ref.getFromAddress() + "\t" + ref.getReferenceType() + "\t" + (caller == null ? "<none>" : caller.getName(true)));
            }
            out.println();
        }
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
