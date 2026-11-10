import { DataTable, LinkButton } from '../../components/shared/Primitives';
import { formatTime } from '../incidents/incident-api';
import { outcomeName, usd, type AIReport, type Attempt } from './ai-api';

export function AttemptsTable({items}: {items:Attempt[]}){
 return <DataTable columns={['Provedor e modelo','Destino','Resultado','Tokens informados','Custo e reserva','Horário']}
  empty="Nenhuma tentativa registrada." rows={items.map(item=>[
   <>{item.providerName} · <code>{item.model}</code>{item.actualModel&&item.actualModel!==item.model&&<div className="secondary">Usado: {item.actualModel}</div>}{item.fallback&&<div className="secondary">Fallback</div>}</>,
   item.external?'Externo autorizado':'Rede local',
   <>{outcomeName[item.outcome]??item.outcome}{item.cooldownUntil&&<div className="secondary">Espera até {formatTime(item.cooldownUntil)}</div>}</>,
   item.inputTokens===null||item.outputTokens===null?'Não informados':`${item.inputTokens} entrada / ${item.outputTokens} saída`,
   <>{item.estimatedNanos===null?'Sem estimativa':`${usd(item.estimatedNanos)} estimado`}<div className="secondary">{usd(item.reservedNanos)} reservado</div></>,
   formatTime(item.createdAt),
  ])}/>;
}

function References({ids}: {ids:number[]}){
 if(!ids.length)return null;
 return <div className="head-actions mode-notice">{ids.map(id=><a key={id} className="btn" href={`#evidence-${id}`} onClick={event=>{
  const evidence = document.getElementById(`evidence-${id}`);
  const details = evidence?.querySelector('details');
  if (!details || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
  details.open = true;
 }}>Evidência #{id}</a>)}</div>;
}

function Texts({label,items}: {label:string;items:string[]}){
 return items.length>0&&<div className="section"><h3 className="section-title">{label}</h3><ul>{items.map((text,index)=><li key={index}>{text}</li>)}</ul></div>;
}

export function AnalysisReport({report}: {report:AIReport}){
 return <section className="section panel panel-pad">
  <h2 className="section-title">{report.inconclusive?'Análise inconclusiva':'Relatório da investigação'}</h2>
  <p className="secondary incident-text">{report.summary}</p>
  {report.inconclusive&&<p className="notice">Os dados coletados ainda não confirmam a causa. Confira as limitações e as evidências ausentes antes de decidir o próximo passo.</p>}
  {report.affectedServices.length>0&&<p>Serviços afetados: {report.affectedServices.join(', ')}</p>}
  {report.facts.length>0&&<div className="section">
   <h3 className="section-title">Fatos observados</h3>
   <p className="secondary">Cada observação aponta para o dado coletado que a sustenta.</p>
   {report.facts.map((fact,index)=><div key={index} className="list-row">
    <div><p>{fact.text}</p><References ids={fact.evidenceIds}/></div>
   </div>)}
  </div>}
  {report.hypotheses.length>0&&<div className="section">
   <h3 className="section-title">Hipóteses de causa</h3>
   <p className="secondary">Use as evidências para verificar cada hipótese antes de agir.</p>
   {report.hypotheses.map((item,index)=><details key={index} className="panel panel-pad">
    <summary>{item.text}</summary>
    <p>Favoráveis</p><References ids={item.supporting}/>
    {item.contrary.length>0&&<><p>Contrárias</p><References ids={item.contrary}/></>}
    <Texts label="Evidências ausentes" items={item.missing}/>
   </details>)}
  </div>}
  {report.recommendations.length>0&&<div className="section">
   <h3 className="section-title">Recomendações</h3>
   <p className="secondary">São próximos passos para verificar. Abra cada item para avaliar o risco e a evidência antes de agir.</p>
   {report.recommendations.map((item,index)=><details key={index} className="panel panel-pad">
    <summary>{item.text}</summary><p className="secondary">Risco: {item.risk}</p><References ids={item.evidenceIds}/>
   </details>)}
  </div>}
  <Texts label="Evidências ausentes" items={report.missingEvidence}/>
  <Texts label="Limitações" items={report.limitations}/>
  {report.risks.length>0&&<details className="section"><summary>Riscos adicionais</summary><Texts label="Riscos" items={report.risks}/></details>}
  <LinkButton to="/investigations">Voltar às investigações</LinkButton>
 </section>;
}
