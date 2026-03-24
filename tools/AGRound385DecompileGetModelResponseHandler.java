//@category Analysis
// Decompile LanguageServerService_GetModelResponse_Handler and func1

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound385DecompileGetModelResponseHandler extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round385_get_model_response_handler.txt";
    private static final long[] TARGETS = {
        0x1009cef90L, // _LanguageServerService_GetModelResponse_Handler
        0x1009cf1a0L  // _LanguageServerService_GetModelResponse_Handler.func1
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
