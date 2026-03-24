//@category Analysis
//Dump first int list used by HandleCommandOrTab

import ghidra.app.script.GhidraScript;
import ghidra.program.model.mem.Memory;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound208DumpHandleIntList extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round208_handle_intlist.txt";
    @Override
    public void run() throws Exception {
        Memory mem = currentProgram.getMemory();
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        long count = mem.getLong(toAddr(0x108e15338L));
        long ptr = mem.getLong(toAddr(0x108e15330L));
        out.println(String.format("PTR=0x%x COUNT=%d", ptr, count));
        for (int i = 0; i < count && i < 64; i++) {
            int v = mem.getInt(toAddr(ptr + i * 4L));
            out.println(String.format("[%d] = %d (0x%x)", i, v, v));
        }
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
