//@category Analysis
// Decompile connect GetChatMessage wrappers and ServerStream msg path.

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound386DecompileConnectGetChatMessage extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round386_connect_getchatmessage.txt";
    private static final long[] TARGETS = {
        0x101540450L, // apiServerServiceClient.GetChatMessage
        0x101652210L, // ServerStreamForClient<GetChatMessageResponse>.Msg
        0x101652290L, // ServerStreamForClient<GetChatMessageResponse>.Receive
        0x101651770L  // connect.Client<GetChatMessageRequest,GetChatMessageResponse>
    };

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            for (long target : TARGETS) {
                out.println("============================================================");
                out.println(String.format("TARGET=0x%x", target));
                Function f = fm.getFunctionAt(toAddr(target));
                out.println("FUNCTION=" + (f == null ? "<none>" : f.getName(true)));
                if (f == null) continue;
                DecompileResults res = decomp.decompileFunction(f, 180, monitor);
                if (res.decompileCompleted() && res.getDecompiledFunction() != null) {
                    out.println(res.getDecompiledFunction().getC());
                } else {
                    out.println("[DECOMPILATION FAILED]");
                }
                out.println();
            }
        }
        decomp.dispose();
        println("Wrote " + OUTPUT_FILE);
    }
}
