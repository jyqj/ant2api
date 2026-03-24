//@category Analysis
import ghidra.app.script.GhidraScript;
import ghidra.app.decompiler.*;
import ghidra.program.model.listing.*;
import java.io.*;
public class AGRound239RecordCmdReqMoreGetters extends GhidraScript {
  static final long[] ADDRS={0x1009023f0L,0x100902410L,0x100902430L,0x100902450L,0x100902470L,0x100902490L,0x1009024b0L,0x100902570L,0x1009025a0L};
  public void run() throws Exception {
    DecompInterface d=new DecompInterface(); d.openProgram(currentProgram);
    FunctionManager fm=currentProgram.getFunctionManager();
    try(PrintWriter out=new PrintWriter(new FileWriter("/tmp/ghidra_round239_record_cmd_req_more_getters.txt"))){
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
    println("Wrote /tmp/ghidra_round239_record_cmd_req_more_getters.txt");
  }
}
