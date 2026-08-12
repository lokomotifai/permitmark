"use strict";
const node=(tag,text)=>{const item=document.createElement(tag);item.textContent=String(text);return item};
const pair=(root,label,value)=>{root.append(node("dt",label),node("dd",value))};
async function json(path){const response=await fetch(path,{method:"GET",cache:"no-store",credentials:"omit"});if(!response.ok)throw new Error("unavailable");return response.json()}
async function load(){
  try{
    const [status,policy,integrity,decisions]=await Promise.all([json("/api/v1/status"),json("/api/v1/policy"),json("/api/v1/integrity"),json("/api/v1/decisions?limit=20")]);
    const readiness=document.getElementById("readiness");readiness.textContent=status.ready?"Ready":"Blocked";readiness.className=status.ready?"ready":"blocked";
    const components=document.getElementById("components");for(const component of status.components){components.append(node("li",component.name+" — "+component.status+" — "+component.code))}
    const policyRoot=document.getElementById("policy");pair(policyRoot,"Label",policy.label);pair(policyRoot,"Path",policy.path);pair(policyRoot,"Digest",policy.digest);pair(policyRoot,"Default",policy.default);
    const rules=document.getElementById("rules");for(const rule of policy.rules){rules.append(node("li",rule.id+" — "+rule.decision+" — "+rule.secret_names.join(", ")))}
    const integrityRoot=document.getElementById("integrity");pair(integrityRoot,"Valid",integrity.valid);pair(integrityRoot,"Chain",integrity.chain_id);pair(integrityRoot,"Sequence",integrity.final_sequence);pair(integrityRoot,"Head",integrity.chain_head);pair(integrityRoot,"Anchor",integrity.anchor_match);
    const decisionRoot=document.getElementById("decisions");for(const decision of decisions.decisions){decisionRoot.append(node("li",decision.timestamp+" — "+decision.policy_rule+" — "+decision.secret_name+" — "+decision.decision))}
  }catch(_){const readiness=document.getElementById("readiness");readiness.textContent="Unavailable";readiness.className="blocked"}
}
load();
