//@category Analysis
import ghidra.app.script.GhidraScript;
import ghidra.app.decompiler.*;
import ghidra.program.model.listing.*;
import java.io.*;
public class AGRound242DecompileShrinkHelpers extends GhidraScript {
  static final long[] ADDRS={0x1013ed6f0L,0x1013edaa0L};
  public void run() throws Exception {
    DecompInterface d=new DecompInterface(); d.openProgram(currentProgram);
    FunctionManager fm=currentProgram.getFunctionManager();
    try(PrintWriter out=new PrintWriter(new FileWriter("/tmp/ghidra_round242_shrink_helpers.txt"))){
      for(long a:ADDRS){
        Function f=fm.getFunctionAt(toAddr(a));
        out.println("=== 0x"+Long.toHexString(a)+" "+(f==null?"<none>":f.getName(true))+" ===");
        if(f!=null){
          DecompileResults r=d.decompileFunction(f,120,monitor);
          if(r.decompileCompleted() && r.getDecompiledFunction()!=null) out.println(r.getDecompiledFunction().getC());
          else out.println("[DECOMPILATION FAILED] "+r.getErrorMessage());
        }
        out.println();
      }
    }
    d.dispose();
    println("Wrote /tmp/ghidra_round242_shrink_helpers.txt");
  }
}
