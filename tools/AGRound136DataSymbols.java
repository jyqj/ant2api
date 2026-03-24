//@category Analysis
//Dump symbol names and pointer contents at specific data addresses

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Data;
import ghidra.program.model.mem.MemoryAccessException;
import ghidra.program.model.symbol.Symbol;
import ghidra.program.model.symbol.SymbolIterator;
import ghidra.program.model.symbol.SymbolTable;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound136DataSymbols extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round136_data_symbols.txt";
    private static final long[] TARGETS = {
        0x1079879c0L,
        0x1079879f0L,
        0x107987a20L,
        0x107987a50L,
        0x107981d28L,
        0x107981d50L,
        0x107981d78L,
        0x107981da0L,
        0x107981dc8L,
        0x1079e1f90L
    };

    private void writeSymbols(PrintWriter out, SymbolTable symtab, Address addr) {
        SymbolIterator it = symtab.getSymbolsAsIterator(addr);
        boolean any = false;
        while (it.hasNext()) {
            any = true;
            Symbol sym = it.next();
            out.println("symbol: " + sym.getName(true));
        }
        if (!any) {
            out.println("symbol: <none>");
        }
    }

    @Override
    public void run() throws Exception {
        SymbolTable symtab = currentProgram.getSymbolTable();
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        for (long value : TARGETS) {
            Address addr = toAddr(value);
            out.println("===== 0x" + Long.toHexString(value) + " =====");
            writeSymbols(out, symtab, addr);
            Data data = getDataAt(addr);
            if (data != null) {
                out.println("data: " + data);
                out.println("datatype: " + data.getDataType().getName());
            } else {
                out.println("data: <none>");
            }
            for (int i = 0; i < 4; i++) {
                Address slot = addr.add(i * 8L);
                try {
                    long ptr = getLong(slot);
                    long unsignedPtr = ptr;
                    out.println(String.format("qword[%d] @ %s = 0x%x", i, slot, unsignedPtr));
                    writeSymbols(out, symtab, toAddr(unsignedPtr));
                } catch (MemoryAccessException e) {
                    out.println("qword[" + i + "]: <memerr> " + e.getMessage());
                } catch (Exception e) {
                    out.println("qword[" + i + "]: <err> " + e.getMessage());
                }
            }
            out.println();
        }
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
