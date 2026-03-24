//@category Analysis
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.*;
import java.io.*;
public class AGRound252ScanPinned48More extends GhidraScript {
  static final long[] ADDRS={0x10151e290L,0x1015019b0L};
  public void run() throws Exception {
    Listing l=currentProgram.getListing();
    FunctionManager fm=currentProgram.getFunctionManager();
    try(PrintWriter out=new PrintWriter(new FileWriter("/tmp/ghidra_round252_scan_pinned48_more.txt"))){
      for(long a:ADDRS){
        Function f=fm.getFunctionAt(toAddr(a));
        out.println("=== 0x"+Long.toHexString(a)+" "+(f==null?"<none>":f.getName(true))+" ===");
        Instruction inst=l.getInstructionAt(f.getEntryPoint());
        while(inst!=null && f.getBody().contains(inst.getAddress())){
          String s=inst.toString();
          if(s.contains("#0x48")||s.contains("#48]")) out.println(inst.getAddress()+"\t"+s);
          inst=inst.getNext();
        }
        out.println();
      }
    }
    println("Wrote /tmp/ghidra_round252_scan_pinned48_more.txt");
  }
}
