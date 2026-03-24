//@category Analysis
// Dump raw bytes around CortexStepType descriptor region

import ghidra.app.script.GhidraScript;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound338DumpStepTypeEnumHex extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round338_step_type_hex.txt";
    private static final long TARGET = 0x1022f1817L;

    @Override
    public void run() throws Exception {
        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            out.println(String.format("TARGET=0x%x", TARGET));
            for (int row = -4; row < 32; row++) {
                long base = TARGET + row * 16L;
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
        }
        println("Wrote " + OUTPUT_FILE);
    }
}
