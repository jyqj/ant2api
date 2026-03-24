//@category Analysis
//Extract all NUL-terminated ASCII strings with selected prefixes

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.mem.Memory;
import ghidra.program.model.mem.MemoryBlock;
import java.io.FileWriter;
import java.io.PrintWriter;
import java.nio.charset.StandardCharsets;
import java.util.LinkedHashSet;
import java.util.Set;

public class AGRound210ExtractPrefixStrings extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round210_prefix_strings.txt";
    private static final String[] PREFIXES = {
        "COMMAND_REQUEST_SOURCE_",
        "PROVIDER_SOURCE_"
    };

    private static boolean printable(int c) {
        return c >= 32 && c < 127;
    }

    @Override
    public void run() throws Exception {
        Memory mem = currentProgram.getMemory();
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        for (String prefix : PREFIXES) {
            Set<String> found = new LinkedHashSet<>();
            byte[] needle = prefix.getBytes(StandardCharsets.UTF_8);
            for (MemoryBlock block : mem.getBlocks()) {
                if (!block.isInitialized() || !block.isRead()) continue;
                Address cur = block.getStart();
                while (cur != null && cur.compareTo(block.getEnd()) <= 0) {
                    Address hit = mem.findBytes(cur, block.getEnd(), needle, null, true, monitor);
                    if (hit == null) break;
                    StringBuilder sb = new StringBuilder();
                    long off = hit.getOffset();
                    while (true) {
                        byte b = mem.getByte(toAddr(off));
                        int c = b & 0xff;
                        if (c == 0 || !printable(c)) break;
                        sb.append((char)c);
                        off++;
                    }
                    found.add(sb.toString());
                    cur = hit.add(needle.length);
                }
            }
            out.println("=== " + prefix + " ===");
            for (String s : found) out.println(s);
            out.println();
        }
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
