//@category Analysis
// Decompile pre-hook MCP wrapper and allow_tool MCP caller

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound348DecompilePreHookMcp extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round348_prehook_mcp.txt";
    private static final long[] TARGETS = {
        0x101438d90L, // NewCustomPreHooksMcpHook.func1
        0x10143d220L  // callMCPTool allow_tool/deny_reason/overwrite
    };

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            for (long t : TARGETS) {
                out.println("============================================================");
                out.println(String.format("TARGET=0x%x", t));
                Function f = fm.getFunctionAt(toAddr(t));
                if (f == null) {
                    out.println("[NO FUNCTION]");
                    continue;
                }
                out.println("FUNCTION=" + f.getName(true));
                out.println("SIZE=" + f.getBody().getNumAddresses());
                DecompileResults res = decomp.decompileFunction(f, 120, monitor);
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
