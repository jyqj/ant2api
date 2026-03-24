//@category Analysis
// Inspect pointer/data chains for tab-model protojson target and channel payload helpers.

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

public class AGRound376InspectTabModelTypes extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round376_tabmodel_types.txt";
    private static final long[] TARGETS = {
        0x10795ae00L, // PTR_DAT_10795ae00
        0x10882d620L, // DAT_10882d620
        0x10795ade0L  // PTR_FUN_10795ade0
    };

    @Override
    public void run() throws Exception {
        SymbolTable symtab = currentProgram.getSymbolTable();
        ReferenceManager refs = currentProgram.getReferenceManager();
        FunctionManager funcs = currentProgram.getFunctionManager();
        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            for (long target : TARGETS) {
                Address addr = toAddr(target);
                out.println("============================================================");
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
                    long cur = target + i * 8L;
                    Address a = toAddr(cur);
                    try {
                        long q = getLong(a);
                        out.println(String.format("QWORD[%d] 0x%x -> 0x%x", i, cur, q));
                        SymbolIterator qs = symtab.getSymbolsAsIterator(toAddr(q));
                        while (qs.hasNext()) {
                            out.println("  QWORD_SYMBOL=" + qs.next().getName(true));
                        }
                        Data qd = getDataAt(toAddr(q));
                        if (qd == null) qd = getDataContaining(toAddr(q));
                        if (qd != null) {
                            out.println("  QWORD_DATA=" + qd.toString());
                            out.println("  QWORD_DATATYPE=" + qd.getDataType().getName());
                        }
                        Function qf = funcs.getFunctionAt(toAddr(q));
                        if (qf != null) {
                            out.println("  QWORD_FUNCTION=" + qf.getName(true));
                        }
                    } catch (Exception e) {
                        out.println(String.format("QWORD[%d] 0x%x -> <err %s>", i, cur, e.getClass().getSimpleName()));
                    }
                }

                out.println("--- REFS ---");
                for (Reference ref : refs.getReferencesTo(addr)) {
                    Function f = funcs.getFunctionContaining(ref.getFromAddress());
                    out.println(ref.getFromAddress() + "\t" + ref.getReferenceType() + "\t" +
                        (f == null ? "<no-func>" : f.getName(true)));
                }
            }
        }
        println("Wrote " + OUTPUT_FILE);
    }
}
