//@category Analysis
//Dump ASCII strings at selected addresses

import ghidra.app.script.GhidraScript;
import ghidra.program.model.mem.Memory;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound179DumpMapStrings extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round179_map_strings.txt";
    private static final long[][] TARGETS = {
        {0x102043e31L, 0x10},
        {0x1020632b3L, 0x12},
        {0x101ff82a5L, 0x0c},
        {0x102043e41L, 0x10},
        {0x101ff82b1L, 0x0c},
        {0x101f5db3bL, 0x03},
        {0x101ff82bdL, 0x0c},
        {0x101fca4e8L, 0x0a},
        {0x102043e51L, 0x10},
        {0x101f9eaceL, 0x08},
        {0x1020632c5L, 0x12}
    };

    @Override
    public void run() throws Exception {
        Memory mem = currentProgram.getMemory();
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        for (long[] t : TARGETS) {
            long addr = t[0];
            int len = (int)t[1];
            byte[] buf = new byte[len];
            mem.getBytes(toAddr(addr), buf);
            String s = new String(buf, java.nio.charset.StandardCharsets.UTF_8);
            out.println(String.format("0x%x len=%d :: %s", addr, len, s));
        }
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
