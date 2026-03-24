//@category Analysis
import ghidra.app.script.GhidraScript;
import ghidra.app.decompiler.*;
import ghidra.program.model.listing.*;
import java.io.*;
public class AGRound229CommandUsageGetters extends GhidraScript {
  static final long[] ADDRS={0x1018115e0L,0x101811610L,0x101811640L,0x101811660L,0x101811690L,0x1018116c0L,0x1018116f0L,0x101811780L,0x1018117a0L,0x101811810L};
  public void run() throws Exception {
    DecompInterface d=new DecompInterface(); d.openProgram(currentProgram);
    FunctionManager fm=currentProgram.getFunctionManager();
    try(PrintWriter out=new PrintWriter(new FileWriter("/tmp/ghidra_round229_command_usage_getters.txt"))){
      for(long a:ADDRS){
        Function f=fm.getFunctionAt(toAddr(a));
        out.println("=== 0x"+Long.toHexString(a)+" "+(f==null?"<none>":f.getName(true))+" ===");
        if(f!=null){
          DecompileResults r=d.decompileFunction(f,60,monitor);
          if(r.decompileCompleted() && r.getDecompiledFunction()!=null) out.println(r.getDecompiledFunction().getC());
          else out.println("[DECOMPILATION FAILED] "+r.getErrorMessage());
        }
        out.println();
      }
    }
    d.dispose();
    println("Wrote /tmp/ghidra_round229_command_usage_getters.txt");
  }
}
