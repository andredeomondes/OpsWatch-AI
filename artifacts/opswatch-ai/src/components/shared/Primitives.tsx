import { type ReactNode } from 'react';
import { Link } from 'react-router-dom';
import { motion } from 'framer-motion';
import { ChevronDown, ChevronLeft, ChevronRight, Search, X } from 'lucide-react';

export function PageHeader({ title, subtitle, actions }: { title:string; subtitle?:string; actions?:ReactNode }) {
 return <div className="page-head"><div><h1 className="page-title">{title}</h1>{subtitle&&<p className="page-subtitle">{subtitle}</p>}</div>{actions&&<div className="head-actions">{actions}</div>}</div>;
}
export function Button({ children, onClick, variant='', type='button', disabled=false, title }: {children:ReactNode;onClick?:()=>void;variant?:string;type?:'button'|'submit';disabled?:boolean;title?:string}) {
 return <button type={type} className={`btn ${variant}`} onClick={onClick} disabled={disabled} title={title}>{children}</button>;
}
export function StateText({ value }: {value:string}) {
 const dim = ['Healthy','Saudável','Resolvido','Concluída','Conectado (simulado)','Normal'].includes(value);
 return <span className="status"><i className={`dot ${dim?'':'dim'}`}/>{value}</span>;
}
export function Severity({ value }: {value:string}) {
 const level = value==='Crítica'?'high':value==='Alta'?'':'low';
 return <span className="severity"><i className={`severity-mark ${level}`}/>{value}</span>;
}
export function EmptyState({ title, detail }: {title:string;detail:string}) { return <div className="empty"><strong>{title}</strong>{detail}</div>; }
export function SearchBox({ value,onChange,placeholder='Buscar' }: {value:string;onChange:(v:string)=>void;placeholder?:string}) {
 return <label className="search-wrap"><Search/><input className="input search-input" value={value} onChange={e=>onChange(e.target.value)} placeholder={placeholder} aria-label={placeholder}/></label>;
}
export function Select({ value,onChange,options,ariaLabel }: {value:string;onChange:(v:string)=>void;options:string[];ariaLabel:string}) {
 return <label style={{position:'relative'}}><select className="select" value={value} aria-label={ariaLabel} onChange={e=>onChange(e.target.value)}>{options.map(o=><option key={o} value={o}>{o}</option>)}</select><ChevronDown aria-hidden="true" style={{position:'absolute',right:8,top:10,width:12,height:12,pointerEvents:'none',color:'var(--muted)'}}/></label>;
}
export function DataTable({columns,rows,empty='Nenhum registro encontrado.'}:{columns:string[];rows:ReactNode[][];empty?:string}) {
 return <div className="panel table-wrap"><table className="table-stack"><thead><tr>{columns.map((col,i)=><th key={i}>{col}</th>)}</tr></thead><tbody>{rows.length?rows.map((row,i)=><tr key={i}>{row.map((cell,j)=><td key={j} data-label={columns[j]}>{cell}</td>)}</tr>):<tr><td colSpan={columns.length}><EmptyState title="Sem resultados" detail={empty}/></td></tr>}</tbody></table></div>;
}
export function Pager({total,page,size,onPage}:{total:number;page:number;size:number;onPage:(p:number)=>void}) {
 const pages=Math.max(1,Math.ceil(total/size));
 return <div className="table-footer"><span>{total?`${Math.min((page-1)*size+1,total)}–${Math.min(page*size,total)} de ${total}`:'0 resultados'}</span><div className="pagination"><Button onClick={()=>onPage(Math.max(1,page-1))} disabled={page<=1}><ChevronLeft/></Button><span className="mono" style={{padding:'7px 5px'}}>{page} / {pages}</span><Button onClick={()=>onPage(Math.min(pages,page+1))} disabled={page>=pages}><ChevronRight/></Button></div></div>;
}
export function Dialog({title,children,onClose}:{title:string;children:ReactNode;onClose:()=>void}) {
 return <motion.div className="modal-backdrop" role="presentation" initial={{opacity:0}} animate={{opacity:1}} transition={{duration:.2}} onMouseDown={e=>{if(e.target===e.currentTarget)onClose();}} onKeyDown={e=>{if(e.key==='Escape')onClose();}}><motion.section className="modal" role="dialog" aria-modal="true" aria-label={title} initial={{opacity:0,y:18,scale:.97}} animate={{opacity:1,y:0,scale:1}} transition={{type:'spring',stiffness:380,damping:32}}><div className="modal-head"><h2 className="modal-title">{title}</h2><button className="icon-button" aria-label="Fechar" onClick={onClose} autoFocus><X/></button></div>{children}</motion.section></motion.div>;
}
export function LinkButton({to,children}:{to:string;children:ReactNode}) { return <Link className="btn" to={to}>{children}</Link>; }
export function TableLink({to,children}:{to:string;children:ReactNode}) { return <Link to={to} className="primary-cell">{children}</Link>; }
