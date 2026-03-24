//@category Analysis
//Dump helper data used by BuildCompletionsRequest

import ghidra.app.script.GhidraScript;
import ghidra.program.model.mem.Memory;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound199DumpBuildCompData extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round199_buildcomp_data.txt";
    @Override
    public void run() throws Exception {
        Memory mem = currentProgram.getMemory();
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        long count = mem.getLong(toAddr(0x108e15358L));
        long ptr = mem.getLong(toAddr(0x108e15350L));
        out.println(String.format("LIST_PTR=0x%x COUNT=%d", ptr, count));
        for (int i = 0; i < count && i < 32; i++) {
            int v = mem.getInt(toAddr(ptr + i * 4L));
            out.println(String.format("list[%d]=%d (0x%x)", i, v, v));
        }
        long mapPtr = mem.getLong(toAddr(0x108eb4ad8L));
        out.println(String.format("MAP_FALLBACK_PTR=0x%x", mapPtr));
        for (int i = 0; i < 8; i++) {
            long q = mem.getLong(toAddr(mapPtr + i * 8L));
            out.println(String.format("qword[%d]=0x%x", i, q));
        }
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
