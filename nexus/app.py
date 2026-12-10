"""KEYFORGE NEXUS desktop. Run with python -m nexus.app from release root."""
import queue
import threading
import tkinter as tk
from tkinter import ttk, filedialog, messagebox
from .client import Keyforge, EngineError, FAULTS, MONITOR_FAULTS

ICON_PNG = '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'

class Desktop:
    """Native Tk application with a single, explicit generation workflow."""
    def __init__(self, root, client=None):
        self.root=root; self.client=client or Keyforge(); self.pending=False
        self.results=queue.Queue(); self.actions=[]; self.inputs=[]; self.caps={}
        root.title('EVA-GALAXY | KEYFORGE 1.0'); root.geometry('980x780'); root.minsize(840,740)
        bg='#07111f'; panel='#102037'; ink='#e8f1ff'; muted='#a7b9d2'; blue='#286bd6'; edge='#263d58'
        root.configure(bg=bg); root.protocol('WM_DELETE_WINDOW',self.close)
        self.brand_icon=tk.PhotoImage(data=ICON_PNG); root.iconphoto(True,self.brand_icon)
        style=ttk.Style(root); style.theme_use('clam')
        style.configure('.',background=bg,foreground=ink,fieldbackground=panel,bordercolor=edge,lightcolor=edge,darkcolor=edge,font=('TkDefaultFont',11))
        style.configure('TFrame',background=bg); style.configure('Panel.TFrame',background=panel)
        style.configure('TLabel',background=bg,foreground=ink)
        style.configure('Panel.TLabel',background=panel,foreground=ink)
        style.configure('Muted.TLabel',background=panel,foreground=muted,font=('TkDefaultFont',10))
        style.configure('Title.TLabel',font=('TkDefaultFont',25,'bold'),foreground='#eaf3ff')
        style.configure('Subtitle.TLabel',foreground=muted,font=('TkDefaultFont',10))
        style.configure('Section.TLabel',background=panel,foreground=ink,font=('TkDefaultFont',16,'bold'))
        style.configure('Eyebrow.TLabel',background=panel,foreground='#91baff',font=('TkDefaultFont',10,'bold'))
        style.configure('TRadiobutton',background=panel,foreground=ink,padding=(0,3)); style.configure('TCheckbutton',background=panel,foreground=ink,padding=(0,3))
        for kind in ('TRadiobutton','TCheckbutton'):
            style.map(kind,background=[('active',panel)],foreground=[('disabled','#71829d')],indicatorcolor=[('selected',blue)])
        style.configure('TButton',padding=(16,10),font=('TkDefaultFont',11,'bold'),background=blue,foreground='#ffffff',bordercolor=blue,lightcolor=blue,darkcolor=blue)
        style.map('TButton',background=[('disabled','#20314a'),('pressed','#1e56ad'),('active','#387ee4')],foreground=[('disabled','#8899b1')])
        style.configure('Secondary.TButton',background='#1c314e',bordercolor='#385477',lightcolor='#385477',darkcolor='#385477')
        style.map('Secondary.TButton',background=[('disabled','#20314a'),('pressed','#1e426f'),('active','#2a4a72')])
        style.configure('TCombobox',padding=6,arrowsize=14,foreground=ink,fieldbackground='#172b45',background='#172b45',arrowcolor='#a6caff',selectbackground='#172b45',selectforeground=ink)
        style.map('TCombobox',fieldbackground=[('readonly','#172b45'),('disabled','#102037')],foreground=[('disabled','#71829d'),('readonly',ink)])
        root.option_add('*TCombobox*Listbox.background','#172b45'); root.option_add('*TCombobox*Listbox.foreground',ink); root.option_add('*TCombobox*Listbox.selectBackground',blue)
        style.configure('Vertical.TScrollbar',background='#253f5c',troughcolor='#0a1729',bordercolor='#263d58',arrowcolor='#a7b9d2',lightcolor='#253f5c',darkcolor='#253f5c')
        style.configure('TNotebook',background=bg,borderwidth=0,tabmargins=(0,0,0,0))
        style.configure('TNotebook.Tab',padding=(18,8),background='#14243b',foreground=muted,bordercolor=edge,font=('TkDefaultFont',11,'bold'))
        style.map('TNotebook.Tab',background=[('selected',panel),('active','#1d3656')],foreground=[('selected','#b0d5ff'),('active',ink)])
        body=ttk.Frame(root,padding=(24,16)); body.pack(fill='both',expand=True)
        header=ttk.Frame(body); header.pack(fill='x')
        self.header_icon=self.brand_icon.zoom(3).subsample(4)
        ttk.Label(header,image=self.header_icon).pack(side='left',padx=(0,16))
        heading=ttk.Frame(header); heading.pack(side='left',fill='x',expand=True)
        ttk.Label(heading,text='EVA-GALAXY  /  KEYFORGE',style='Title.TLabel').pack(anchor='w',pady=(5,0))
        ttk.Label(heading,text='VTM LABS   •   Version 1.0',style='Subtitle.TLabel').pack(anchor='w',pady=(3,0))
        tk.Frame(body,height=1,bg=edge).pack(fill='x',pady=(4,12))
        self.tabs=ttk.Notebook(body,height=360); self.tabs.pack(fill='both',expand=True)
        gen=self.tab('Generate'); lab=self.tab('Diagnostics'); ax=self.tab('AXIOM'); about=self.tab('Settings & help')
        self.bits=tk.StringVar(value='256'); self.ack=tk.BooleanVar(value=False); self.mode=tk.StringVar(value='standard'); self.source=tk.StringVar(value='cpu-rdseed')
        self.title(gen,'Generate a key file','Choose a mode, size and new .bin file in a private folder.')
        modes=ttk.Frame(gen,style='Panel.TFrame'); modes.pack(fill='x',pady=(2,8)); modes.columnconfigure(0,weight=1,uniform='m'); modes.columnconfigure(1,weight=1,uniform='m')
        for i,(value,title,desc) in enumerate((('standard','Standard','Operating-system randomness'),('cpu','CPU Hybrid','OS + processor randomness'))):
            box=tk.Frame(modes,bg=panel,highlightthickness=1,highlightbackground=edge,padx=12,pady=6); box.grid(row=0,column=i,sticky='nsew',padx=(0,6) if i==0 else (6,0))
            radio=ttk.Radiobutton(box,text=title,variable=self.mode,value=value,command=self.refresh_controls); radio.pack(anchor='w'); self.inputs.append(radio)
            ttk.Label(box,text=desc,style='Muted.TLabel').pack(anchor='w')
        controls=ttk.Frame(gen,style='Panel.TFrame'); controls.pack(fill='x',pady=(0,8)); controls.columnconfigure(0,weight=1); controls.columnconfigure(1,weight=1)
        left=ttk.Frame(controls,style='Panel.TFrame'); left.grid(row=0,column=0,sticky='nsew'); right=ttk.Frame(controls,style='Panel.TFrame'); right.grid(row=0,column=1,sticky='nsew')
        self.eyebrow(left,'OUTPUT SIZE'); sizes=ttk.Frame(left,style='Panel.TFrame'); sizes.pack(anchor='w')
        for size in ('256','512','1024'):
            w=ttk.Radiobutton(sizes,text=size+' bit',variable=self.bits,value=size); w.pack(side='left',padx=(0,12)); self.inputs.append(w)
        self.eyebrow(right,'CPU SOURCE'); self.source_select=ttk.Combobox(right,textvariable=self.source,values=(),state='disabled',width=20); self.source_select.pack(anchor='w')
        self.capability=tk.StringVar(value='Checking processor support…'); ttk.Label(gen,textvariable=self.capability,style='Muted.TLabel').pack(anchor='w',pady=(0,8))
        check=ttk.Checkbutton(gen,text='Confirm experimental use',variable=self.ack); check.pack(anchor='w'); self.inputs.append(check)
        self.gen_button=self.button(gen,'Generate key file…',self.choose)
        self.title(lab,'Diagnostics & extraction','Run checks against built-in public sample data.')
        self.fault=tk.StringVar(value='normal'); self.mfault=tk.StringVar(value='normal'); self.lab_bits=tk.StringVar(value='256')
        for title,var,values,label,fn in [('SOURCE HEALTH',self.fault,FAULTS,'Run diagnostics',self.simulate),('BATCH MONITOR',self.mfault,MONITOR_FAULTS,'Run monitor',self.monitor),('JOINT EXTRACTION',self.lab_bits,('256','512','1024'),'Run extraction',self.extract)]:
            r=ttk.Frame(lab,style='Panel.TFrame'); r.pack(fill='x',pady=(6,6)); self.eyebrow(r,title)
            line=ttk.Frame(r,style='Panel.TFrame'); line.pack(fill='x'); c=ttk.Combobox(line,textvariable=var,values=values,state='readonly',width=22); c.pack(side='left',padx=(0,12)); self.inputs.append(c); self.button(line,label,fn,inline=True)
        self.title(ax,'AXIOM','Calculate extraction bounds and resource requirements for the built-in model.')
        self.button(ax,'Calculate resource bounds',lambda:self.start(self.client.assess_resources_example,'AXIOM'))
        self.text(ax,'Results describe the supplied model and its assumptions, not measured hardware security.',muted=True)
        self.title(about,'Settings & help','Engine, processor and application information.')
        self.text(about,'Version 1.0 supports Standard and CPU Hybrid generation. CPU Hybrid retains OS randomness as its security foundation. No additional entropy is credited. Experimental use only; no production keys or real secrets.')
        self.button(about,'Check CPU support',lambda:self.start(self.client.cpu_capabilities,'CPU capability check'))
        self.button(about,'Check native engine',lambda:self.start(self.client.check,'Engine'))
        self.button(about,'Run quantum diagnostics',lambda:self.start(self.client.quantum_diagnostics,'QUANTUM diagnostics'))
        self.text(about,'See README.md and USER-GUIDE.md for installation and usage.',muted=True)
        footer=ttk.Frame(body); footer.pack(fill='x',pady=(12,0))
        self.status=tk.StringVar(value='Ready.'); ttk.Label(footer,text='ACTIVITY',style='Subtitle.TLabel').pack(side='left'); ttk.Label(footer,textvariable=self.status,style='Subtitle.TLabel').pack(side='right')
        result=ttk.Frame(body); result.pack(fill='x',pady=(6,0)); self.output=tk.Text(result,height=6,wrap='word',bg='#0a1729',fg='#d3e4f9',relief='flat',highlightthickness=1,highlightbackground=edge,padx=12,pady=9,state='disabled',takefocus=True,font=('TkFixedFont',10)); self.output.pack(side='left',fill='both',expand=True)
        scrollbar=ttk.Scrollbar(result,command=self.output.yview); scrollbar.pack(side='right',fill='y'); self.output.configure(yscrollcommand=scrollbar.set)
        self.show('Ready to generate.'); self.refresh_controls(); root.after(40,self.poll); root.after(80,self.detect_cpu)
    def tab(self,title):
        f=ttk.Frame(self.tabs,padding=(20,12),style='Panel.TFrame'); self.tabs.add(f,text=title); return f
    def title(self,parent,title,sub):
        ttk.Label(parent,text=title,style='Section.TLabel').pack(anchor='w'); self.text(parent,sub,muted=True)
    def eyebrow(self,parent,text):
        ttk.Label(parent,text=text,style='Eyebrow.TLabel').pack(anchor='w',pady=(0,4))
    def text(self,parent,text,muted=False):
        ttk.Label(parent,text=text,wraplength=730,justify='left',style='Muted.TLabel' if muted else 'Panel.TLabel').pack(anchor='w',pady=(3,6))
    def button(self,parent,text,command,inline=False):
        b=ttk.Button(parent,text=text,command=command,style='Secondary.TButton' if inline else 'TButton'); b.pack(side='left' if inline else 'top',anchor='w',pady=(3,5)); self.actions.append(b); return b
    def detect_cpu(self):
        if self.pending: self.root.after(100,self.detect_cpu); return
        self.start(self.client.cpu_capabilities,'CPU capability check')
    def refresh_controls(self):
        sources=tuple('cpu-'+k for k in ('rdseed','rdrand') if self.caps.get(k))
        self.source_select.configure(values=sources,state='readonly' if sources and self.mode.get()=='cpu' and not self.pending else 'disabled')
        if sources and self.source.get() not in sources:self.source.set(sources[0])
        self.gen_button.configure(state='disabled' if self.pending or (self.mode.get()=='cpu' and not sources) else 'normal')
    def choose(self):
        if self.pending:return
        if not self.ack.get():
            messagebox.showwarning('Confirmation required','Confirm experimental use first.',parent=self.root); return
        path=filedialog.asksaveasfilename(parent=self.root,title='Save key file',defaultextension='.bin',filetypes=[('Binary file','*.bin')],confirmoverwrite=False)
        if path:self.generate(path)
    def generate(self,path):
        bits=int(self.bits.get()); ack=self.ack.get(); self.ack.set(False)
        if self.mode.get()=='cpu':
            source=self.source.get()
            self.start(lambda:self.client.generate_supplemental(bits,path,source,acknowledge=ack),'CPU Hybrid')
        else:self.start(lambda:self.client.generate_disposable(bits,path,acknowledge=ack),'Standard generation')
    def simulate(self):
        fault=self.fault.get(); self.start(lambda:self.client.simulate(fault),'Source diagnostics')
    def monitor(self):
        fault=self.mfault.get(); self.start(lambda:self.client.monitor(8,fault),'Batch monitor')
    def extract(self):
        bits=int(self.lab_bits.get()); self.start(lambda:self.client.extract_concatenated_public(bits),'Joint extraction')
    def start(self,work,label):
        if self.pending:return
        self.pending=True
        for b in self.actions+self.inputs:b.configure(state='disabled')
        self.refresh_controls(); self.status.set(label+' running…'); self.show('Working…')
        def worker():
            try:self.results.put((label,True,work()))
            except (EngineError,ValueError) as e:self.results.put((label,False,str(e)))
            except Exception:self.results.put((label,False,'Unexpected local error; operation not confirmed.'))
        threading.Thread(target=worker,daemon=True).start()
    def show(self,text):
        self.output.configure(state='normal'); self.output.delete('1.0','end'); self.output.insert('1.0',text); self.output.configure(state='disabled')
    def poll(self):
        try:label,ok,data=self.results.get_nowait()
        except queue.Empty:pass
        else:
            self.status.set(label+(' completed.' if ok else ' rejected or failed.'))
            if label=='CPU capability check':
                self.caps=data if ok else {}; self.capability.set('Processor support: '+(' • '.join(k.upper()+' '+('available' if self.caps.get(k) else 'unavailable') for k in ('rdseed','rdrand')) if ok else 'not confirmed'))
            if ok and label=='CPU capability check': self.show('Processor capability check complete. Select Standard or CPU Hybrid to continue.')
            elif ok and label=='AXIOM':
                self.show('Model results\n'+(f'Resource minima: {data["minimum_purification_qubits"]} advice qubits; {data["minimum_double_run_queries"]} queries.\n' if 'minimum_purification_qubits' in data else '')+'\n'.join(f'{name} [{data["metrics"][name]}]: '+('conditional exact model zero' if val is None else f'log2 upper bound {val:g}') for name,val in data['log2_upper_bounds'].items()))
            elif ok and label in ('Standard generation','CPU Hybrid'): self.show(f'Key file created successfully.\nOutput: {data["bytes"]*8} bits / {data["bytes"]} bytes\nMode: {label}')
            elif ok:
                import json
                self.show(json.dumps(data,indent=2,ensure_ascii=False) if isinstance(data,(dict,list)) else str(data))
            else:self.show(data)
            self.pending=False
            for b in self.actions+self.inputs:b.configure(state='readonly' if isinstance(b,ttk.Combobox) else 'normal')
            self.refresh_controls()
        self.root.after(40,self.poll)
    def close(self):
        if self.pending:
            messagebox.showinfo('Operation in progress','Wait for the operation to finish before closing.',parent=self.root); return
        self.root.destroy()

def main():
    root=tk.Tk()
    try:Desktop(root)
    except EngineError as e:
        messagebox.showerror('KEYFORGE unavailable',str(e),parent=root); root.destroy(); return 1
    root.mainloop(); return 0

if __name__=='__main__':raise SystemExit(main())
