//@category Analysis
//Dump nearby qwords for enum info symbols

import ghidra.app.script.GhidraScript;
import ghidra.program.model.mem.Memory;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound187DumpEnumInfo extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round187_enuminfo_dump.txt";
    private static final long[] TARGETS = {0x108ebb270L, 0x108ebb278L};
    @Override
    public void run() throws Exception {
        Memory mem = currentProgram.getMemory();
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        for (long t : TARGETS) {
            out.println("============================================================");
            out.println(String.format("BASE=0x%x", t));
            for (int i = -4; i <= 8; i++) {
                long a = t + i * 8L;
                long v = mem.getLong(toAddr(a));
                out.println(String.format("0x%x : 0x%x", a, v));
            }
            out.println();
        }
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
