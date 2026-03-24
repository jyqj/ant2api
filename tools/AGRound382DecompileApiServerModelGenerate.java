//@category Analysis
// Decompile apiServerModelAPI.Generate and related thin stream methods.

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound382DecompileApiServerModelGenerate extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round382_api_server_model_generate.txt";
    private static final long[] TARGETS = {
        0x10141ac20L, // apiServerModelAPI.Generate
        0x10141ad10L, // apiServerModelAPI.ClassifyError
        0x10141ad70L, // apiServerModelAPI.modelRequestToGetChatMessageRequest
        0x10141af60L, // apiServerModelResponseStream.Receive
        0x10141afb0L, // apiServerModelResponseStream.Msg
        0x10141b1f0L, // apiServerModelResponseStream.Err
        0x10141b240L  // apiServerModelResponseStream.Close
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
