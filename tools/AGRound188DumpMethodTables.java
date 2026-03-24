//@category Analysis
//Dump qwords around suspected method table refs

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.mem.Memory;
import ghidra.program.model.symbol.Symbol;
import ghidra.program.model.symbol.SymbolTable;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound188DumpMethodTables extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round188_methodtables.txt";
    private static final long[] BASES = {0x107a41350L, 0x107a414a0L};
    @Override
    public void run() throws Exception {
        Memory mem = currentProgram.getMemory();
        SymbolTable st = currentProgram.getSymbolTable();
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        for (long base : BASES) {
            out.println("============================================================");
            out.println(String.format("BASE=0x%x", base));
            for (int i = -4; i <= 8; i++) {
                long addrVal = base + i * 8L;
                Address addr = toAddr(addrVal);
                try {
                    long value = mem.getLong(addr);
                    Symbol symAt = st.getPrimarySymbol(addr);
                    Symbol symVal = st.getPrimarySymbol(toAddr(value));
                    out.println(String.format("%s%s : 0x%x %s",
                        addr,
                        symAt != null ? "(" + symAt.getName(true) + ")" : "",
                        value,
                        symVal != null ? symVal.getName(true) : ""));
                } catch (Exception e) {
                    out.println(addr + " : <unreadable>");
                }
            }
            out.println();
        }
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
