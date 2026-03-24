//@category Analysis
// Inspect symbols/data/refs for PTR_DAT_1079493b0

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Data;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.symbol.Reference;
import ghidra.program.model.symbol.ReferenceManager;
import ghidra.program.model.symbol.Symbol;
import ghidra.program.model.symbol.SymbolIterator;
import ghidra.program.model.symbol.SymbolTable;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound342InspectAddr1079493b0 extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round342_addr_1079493b0.txt";

    @Override
    public void run() throws Exception {
        long target = 0x1079493b0L;
        Address addr = toAddr(target);
        SymbolTable symtab = currentProgram.getSymbolTable();
        ReferenceManager rm = currentProgram.getReferenceManager();
        FunctionManager fm = currentProgram.getFunctionManager();
        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            out.println(String.format("ADDR=0x%x %s", target, addr));
            SymbolIterator sit = symtab.getSymbolsAsIterator(addr);
            boolean any = false;
            while (sit.hasNext()) {
                any = true;
                Symbol s = sit.next();
                out.println("SYMBOL=" + s.getName(true));
            }
            if (!any) out.println("SYMBOL=<none>");

            Data d = getDataAt(addr);
            if (d == null) d = getDataContaining(addr);
            out.println("DATA=" + (d == null ? "<none>" : d.toString()));
            out.println("DATATYPE=" + (d == null ? "<none>" : d.getDataType().getName()));

            for (int i = 0; i < 8; i++) {
                long a = target + i * 8L;
                try {
                    long v = getLong(toAddr(a));
                    out.println(String.format("QWORD[%d] 0x%x -> 0x%x", i, a, v));
                } catch (Exception e) {
                    out.println(String.format("QWORD[%d] 0x%x -> <err>", i, a));
                }
            }

            out.println("--- REFS ---");
            for (Reference ref : rm.getReferencesTo(addr)) {
                Function f = fm.getFunctionContaining(ref.getFromAddress());
                out.println(ref.getFromAddress() + "\t" + ref.getReferenceType() + "\t" +
                    (f == null ? "<no-func>" : f.getName(true)));
            }
        }
        println("Wrote " + OUTPUT_FILE);
    }
}
