//@category Analysis
// Inspect merge type pointers used by PreToolHookConverter.ToolCallToCortexStep

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Data;
import ghidra.program.model.symbol.Reference;
import ghidra.program.model.symbol.Symbol;
import ghidra.program.model.symbol.SymbolIterator;
import ghidra.program.model.symbol.SymbolTable;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound345InspectMergeTypePtrs extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round345_merge_type_ptrs.txt";
    private static final long[] TARGETS = {
        0x1079493b0L,
        0x107f1ba20L,
        0x107962600L
    };

    @Override
    public void run() throws Exception {
        SymbolTable st = currentProgram.getSymbolTable();
        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            for (long t : TARGETS) {
                Address addr = toAddr(t);
                out.println("============================================================");
                out.println(String.format("ADDR=0x%x %s", t, addr));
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
                    long a = t + i * 8L;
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
                out.println();
            }
        }
        println("Wrote " + OUTPUT_FILE);
    }
}
