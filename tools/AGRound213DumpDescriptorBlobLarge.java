//@category Analysis
//Dump larger bytes around language_server descriptor region

import ghidra.app.script.GhidraScript;
import ghidra.program.model.mem.Memory;
import java.io.FileOutputStream;

public class AGRound213DumpDescriptorBlobLarge extends GhidraScript {
    @Override
    public void run() throws Exception {
        Memory mem = currentProgram.getMemory();
        long start = 0x1022b0000L;
        int size = 0x12000;
        byte[] buf = new byte[size];
        mem.getBytes(toAddr(start), buf);
        try (FileOutputStream fos = new FileOutputStream("/tmp/ghidra_round213_descriptor_blob_large.bin")) {
            fos.write(buf);
        }
        println("Wrote /tmp/ghidra_round213_descriptor_blob_large.bin");
    }
}
