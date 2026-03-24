//@category Analysis
// Dump raw bytes around enum descriptor regions for manual number mapping

import ghidra.app.script.GhidraScript;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound335DumpEnumHex extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round335_enum_hex.txt";
    private static final long[] TARGETS = {
        0x1022f0dd8L, // CortexStepSource descriptor blob hit
        0x1022f042aL  // CortexRequestSource descriptor blob hit
    };

    @Override
    public void run() throws Exception {
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        for (long target : TARGETS) {
            out.println("============================================================");
            out.println(String.format("TARGET=0x%x", target));
            for (int row = -2; row < 16; row++) {
                long base = target + row * 16L;
                StringBuilder hex = new StringBuilder();
                StringBuilder asc = new StringBuilder();
                for (int i = 0; i < 16; i++) {
                    int b = getByte(toAddr(base + i)) & 0xff;
                    if (i > 0) hex.append(' ');
                    hex.append(String.format("%02x", b));
                    asc.append((b >= 32 && b < 127) ? (char) b : '.');
                }
                out.println(String.format("0x%x  %s  %s", base, hex, asc));
            }
            out.println();
        }
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
