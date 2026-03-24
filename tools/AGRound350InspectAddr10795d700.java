//@category Analysis
// Inspect PTR_DAT_10795d700

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Data;
import ghidra.program.model.symbol.Reference;
import ghidra.program.model.symbol.Symbol;
import ghidra.program.model.symbol.SymbolIterator;
import ghidra.program.model.symbol.SymbolTable;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound350InspectAddr10795d700 extends GhidraScript {
    @Override
    public void run() throws Exception {
        long target = 0x10795d700L;
        Address addr = toAddr(target);
        SymbolTable st = currentProgram.getSymbolTable();
        try (PrintWriter out = new PrintWriter(new FileWriter("/tmp/ghidra_round350_addr_10795d700.txt"))) {
            out.println(String.format("ADDR=0x%x %s", target, addr));
            SymbolIterator it = st.getSymbolsAsIterator(addr);
            boolean any = false;
            while (it.hasNext()) {
                any = true;
                Symbol s = it.next();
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
                    out.println(String.format("QWORD[%d] @ 0x%x = 0x%x", i, a, v));
                } catch (Exception e) {
                    out.println(String.format("QWORD[%d] @ 0x%x = <err>", i, a));
                }
            }
            out.println("--- REFS ---");
            for (Reference ref : getReferencesTo(addr)) {
                out.println(ref.getFromAddress() + "\t" + ref.getReferenceType());
            }
        }
        println("Wrote /tmp/ghidra_round350_addr_10795d700.txt");
    }
}
