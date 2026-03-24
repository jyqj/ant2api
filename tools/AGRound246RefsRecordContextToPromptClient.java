//@category Analysis
import ghidra.app.script.GhidraScript;
import ghidra.program.model.symbol.*;
import ghidra.program.model.listing.*;
import java.io.*;
public class AGRound246RefsRecordContextToPromptClient extends GhidraScript {
  static final long[] ADDRS={0x101524240L,0x101540d10L,0x1009036b0L};
  public void run() throws Exception {
    FunctionManager fm=currentProgram.getFunctionManager();
    try(PrintWriter out=new PrintWriter(new FileWriter("/tmp/ghidra_round246_refs_record_context_to_prompt_client.txt"))){
      for(long a:ADDRS){
        out.println("=== 0x"+Long.toHexString(a)+" ===");
        Reference[] refs=getReferencesTo(toAddr(a));
        out.println("REFCOUNT="+refs.length);
        for(Reference r: refs){
          Function f=fm.getFunctionContaining(r.getFromAddress());
          out.println(r.getFromAddress()+" :: "+(f==null?"<none>":f.getName(true))+" :: "+r.getReferenceType());
        }
        out.println();
      }
    }
    println("Wrote /tmp/ghidra_round246_refs_record_context_to_prompt_client.txt");
  }
}
