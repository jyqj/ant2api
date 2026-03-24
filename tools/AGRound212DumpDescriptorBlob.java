//@category Analysis
//Dump bytes around HandleStreamingCommandRequest descriptor hit

import ghidra.app.script.GhidraScript;
import ghidra.program.model.mem.Memory;
import java.io.FileOutputStream;

public class AGRound212DumpDescriptorBlob extends GhidraScript {
    @Override
    public void run() throws Exception {
        Memory mem = currentProgram.getMemory();
        long start = 0x1022b4300L;
        int size = 0x2000;
        byte[] buf = new byte[size];
        mem.getBytes(toAddr(start), buf);
        try (FileOutputStream fos = new FileOutputStream("/tmp/ghidra_round212_descriptor_blob.bin")) {
            fos.write(buf);
        }
        println("Wrote /tmp/ghidra_round212_descriptor_blob.bin");
    }
}
