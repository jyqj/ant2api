//@category Analysis
//Search memory for descriptor-related terms with surrounding context

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.mem.Memory;
import ghidra.program.model.mem.MemoryBlock;
import java.io.FileWriter;
import java.io.PrintWriter;
import java.nio.charset.StandardCharsets;

public class AGRound211SearchDescriptorTerms extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round211_descriptor_terms.txt";
    private static final String[] NEEDLES = {
        "HandleStreamingCommandRequest",
        "request_source",
        "CommandRequestSource",
        "provider_source"
    };
    private static boolean printable(byte b) {
        int c = b & 0xff;
        return c == 9 || c == 10 || c == 13 || (c >= 32 && c < 127);
    }
    @Override
    public void run() throws Exception {
        Memory mem = currentProgram.getMemory();
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        for (String needleStr : NEEDLES) {
            byte[] needle = needleStr.getBytes(StandardCharsets.UTF_8);
            out.println("=== " + needleStr + " ===");
            for (MemoryBlock block : mem.getBlocks()) {
                if (!block.isInitialized() || !block.isRead()) continue;
                Address cur = block.getStart();
                while (cur != null && cur.compareTo(block.getEnd()) <= 0) {
                    Address hit = mem.findBytes(cur, block.getEnd(), needle, null, true, monitor);
                    if (hit == null) break;
                    long off = hit.getOffset();
                    long from = Math.max(block.getStart().getOffset(), off - 128);
                    long to = Math.min(block.getEnd().getOffset(), off + 512);
                    byte[] buf = new byte[(int)(to - from + 1)];
                    mem.getBytes(toAddr(from), buf);
                    StringBuilder sb = new StringBuilder();
                    for (byte b : buf) sb.append(printable(b) ? (char)(b & 0xff) : '.');
                    out.println("HIT=" + hit + " BLOCK=" + block.getName());
                    out.println(sb.toString());
                    out.println();
                    cur = hit.add(needle.length);
                }
            }
            out.println();
        }
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
