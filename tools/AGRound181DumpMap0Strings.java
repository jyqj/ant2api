//@category Analysis
//Dump strings used in codeassistclient.map.init.0 secondary map

import ghidra.app.script.GhidraScript;
import ghidra.program.model.mem.Memory;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound181DumpMap0Strings extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round181_map0_strings.txt";
    private static final long[][] TARGETS = {
        {0x101f63f8cL, 4},
        {0x10200d42dL, 13},
        {0x101f63f90L, 4},
        {0x101f8a139L, 7},
        {0x101f6dbd9L, 5},
        {0x101f63f94L, 4},
        {0x101fca4deL, 10},
        {0x101fb3f16L, 9},
        {0x1020a65c3L, 23}
    };
    @Override
    public void run() throws Exception {
        Memory mem = currentProgram.getMemory();
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        for (long[] t : TARGETS) {
            byte[] buf = new byte[(int)t[1]];
            mem.getBytes(toAddr(t[0]), buf);
            String s = new String(buf, java.nio.charset.StandardCharsets.UTF_8);
            out.println(String.format("0x%x len=%d :: %s", t[0], t[1], s));
        }
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
