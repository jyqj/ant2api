//@category Analysis
//Dump symbols and pointer chains for selected itab/data addresses

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Data;
import ghidra.program.model.symbol.Symbol;
import ghidra.program.model.symbol.SymbolIterator;
import ghidra.program.model.symbol.SymbolTable;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound151DumpItabs extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round151_itabs.txt";
    private static final long[] TARGETS = {
        0x10795a980L,
        0x10795a9c0L,
        0x10795aee0L,
        0x108c7af08L,
        0x108c7af18L,
        0x108c7b080L,
        0x108acfc80L,
        0x108b5ad00L,
        0x1089bdda0L
    };

    private void dumpSyms(PrintWriter out, SymbolTable symtab, Address addr) {
        SymbolIterator it = symtab.getSymbolsAsIterator(addr);
        boolean any = false;
        while (it.hasNext()) {
            any = true;
            Symbol s = it.next();
            out.println("  symbol: " + s.getName(true));
        }
        if (!any) out.println("  symbol: <none>");
    }

    private void dumpData(PrintWriter out, Address addr) {
        Data data = getDataAt(addr);
        if (data == null) data = getDataContaining(addr);
        if (data != null) {
            out.println("  data: " + data);
            out.println("  datatype: " + data.getDataType().getName());
        } else {
            out.println("  data: <none>");
        }
    }

    @Override
    public void run() throws Exception {
        SymbolTable symtab = currentProgram.getSymbolTable();
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        for (long t : TARGETS) {
            Address addr = toAddr(t);
            out.println("============================================================");
            out.println(String.format("TARGET=0x%x @ %s", t, addr));
            dumpSyms(out, symtab, addr);
            dumpData(out, addr);
            for (int i = 0; i < 8; i++) {
                Address slot = addr.add(i * 8L);
                try {
                    long v = getLong(slot);
                    out.println(String.format("  qword[%d] @ %s = 0x%x", i, slot, v));
                    Address pv = toAddr(v);
                    dumpSyms(out, symtab, pv);
                    dumpData(out, pv);
                } catch (Exception e) {
                    out.println("  qword[" + i + "] error: " + e.getMessage());
                }
            }
            out.println();
        }
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
