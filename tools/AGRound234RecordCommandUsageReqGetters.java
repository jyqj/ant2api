//@category Analysis
import ghidra.app.script.GhidraScript;
import ghidra.app.decompiler.*;
import ghidra.program.model.listing.*;
import java.io.*;
public class AGRound234RecordCommandUsageReqGetters extends GhidraScript {
  static final long[] ADDRS={0x100902390L,0x1009023b0L,0x1009023d0L,0x1009024d0L,0x1009024f0L,0x100902550L};
  public void run() throws Exception {
    DecompInterface d=new DecompInterface(); d.openProgram(currentProgram);
    FunctionManager fm=currentProgram.getFunctionManager();
    try(PrintWriter out=new PrintWriter(new FileWriter("/tmp/ghidra_round234_record_command_usage_req_getters.txt"))){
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
    println("Wrote /tmp/ghidra_round234_record_command_usage_req_getters.txt");
  }
}
