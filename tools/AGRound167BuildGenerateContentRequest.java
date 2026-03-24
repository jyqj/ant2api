//@category Analysis
//Decompile BuildGenerateContentRequest for model/request-body analysis

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound167BuildGenerateContentRequest extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round167_build_generate_content_request.txt";
    private static final long TARGET = 0x1014e9840L;

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        Function f = fm.getFunctionAt(toAddr(TARGET));
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        out.println("ADDR=0x" + Long.toHexString(TARGET));
        out.println("FUNCTION=" + (f == null ? "<none>" : f.getName(true)));
        if (f != null) {
            out.println("SIZE=" + f.getBody().getNumAddresses());
            DecompInterface decomp = new DecompInterface();
            decomp.openProgram(currentProgram);
            DecompileResults res = decomp.decompileFunction(f, 240, monitor);
            if (res.decompileCompleted() && res.getDecompiledFunction() != null) {
                out.println(res.getDecompiledFunction().getC());
            } else {
                out.println("[DECOMPILATION FAILED] " + res.getErrorMessage());
            }
            decomp.dispose();
        }
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
