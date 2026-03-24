//@category Analysis
// Inspect data/type symbols used in BuildGenerateContentRequest and getStreamingTextCompletion.

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Data;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.symbol.Reference;
import ghidra.program.model.symbol.Symbol;
import ghidra.program.model.symbol.SymbolIterator;
import ghidra.program.model.symbol.SymbolTable;

import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound394InspectBuilderTypes extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round394_builder_types.txt";
    private static final long[] TARGETS = {
        0x108681000L,
        0x108682480L,
        0x108682e00L,
        0x108f86120L,
        0x108923740L,
        0x108daf160L,
        0x1086a36c0L,
        0x1089b0800L,
        0x108f24600L,
        0x108d6a900L,
        0x1085267c0L,
        0x108fae1c0L,
        0x1085277e0L,
        0x108f4df40L,
        0x109001ea0L,
        0x108e346e0L,
        0x108ac9460L,
        0x108f970e0L,
        0x108e73520L,
        0x108842740L
    };

    @Override
    public void run() throws Exception {
        SymbolTable symtab = currentProgram.getSymbolTable();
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
                if (!any) {
                    out.println("SYMBOL=<none>");
                }

                Data d = getDataAt(addr);
                if (d == null) {
                    d = getDataContaining(addr);
                }
                out.println("DATA=" + (d == null ? "<none>" : d.toString()));
                out.println("DATATYPE=" + (d == null ? "<none>" : d.getDataType().getName()));

                for (int i = 0; i < 4; i++) {
                    long cur = target + i * 8L;
                    try {
                        long q = getLong(toAddr(cur));
                        out.println(String.format("QWORD[%d]=0x%x", i, q));
                        SymbolIterator qs = symtab.getSymbolsAsIterator(toAddr(q));
                        while (qs.hasNext()) {
                            out.println("  QWORD_SYMBOL=" + qs.next().getName(true));
                        }
                        Function qf = funcs.getFunctionAt(toAddr(q));
                        if (qf != null) {
                            out.println("  QWORD_FUNCTION=" + qf.getName(true));
                        }
                    } catch (Exception e) {
                        out.println(String.format("QWORD[%d]=<err %s>", i, e.getClass().getSimpleName()));
                    }
                }

                out.println("-- REFS --");
                for (Reference ref : getReferencesTo(addr)) {
                    Function f = funcs.getFunctionContaining(ref.getFromAddress());
                    out.println(ref.getFromAddress() + "\t" + ref.getReferenceType() + "\t" +
                        (f == null ? "<no-func>" : f.getName(true)));
                }
                out.println();
            }
        }
        println("Wrote " + OUTPUT_FILE);
    }
}
