import{A,Ct as U,F,H,I,L,P as o,R,St as c,U as e,V,Y,_,_t as k,at as m,bt as h,d,ht as f,p,r as y,rt as b,tt as K,v,wt as C,xt as w}from"./index-Bt8JZUEl.js";import{i,t as E}from"./Input-D_lyK-1W.js";import{t as ee}from"./InputNumber-u27U8AJ4.js";import{G as t,J as n,K as r,X,Y as j,Z,o as z,r as P,s}from"./use-memo-Ch30V-DO.js";import{A as T,D,I as B,N,O,R as u,S,a,o as te,r as W,s as ne,v as G,x}from"./browser-p-4UmtDH.js";import{t as q}from"./_common-BnUKsVpJ.js";import{i as J,n as g}from"./format-xSDzBhQp.js";import{t as l}from"./AppIcon-Da2xPTDC.js";var M={name:`Switch`,common:z,self:function(e){let{primaryColor:t,opacityDisabled:n,borderRadius:r,textColor3:I}=e;return{...q,iconColor:I,textColor:`white`,loadingColor:t,opacityDisabled:n,railColor:`rgba(0, 0, 0, .14)`,railColorActive:t,buttonBoxShadow:`0 1px 4px 0 rgba(0, 0, 0, 0.3), inset 0 0 1px 0 rgba(0, 0, 0, 0.05)`,buttonColor:`#FFF`,railBorderRadiusSmall:r,railBorderRadiusMedium:r,railBorderRadiusLarge:r,buttonBorderRadiusSmall:r,buttonBorderRadiusMedium:r,buttonBorderRadiusLarge:r,boxShadowFocus:`0 0 0 2px ${s(t,{alpha:.2})}`}}},re=r(`switch`,`
 height: var(--n-height);
 min-width: var(--n-width);
 vertical-align: middle;
 user-select: none;
 -webkit-user-select: none;
 display: inline-flex;
 outline: none;
 justify-content: center;
 align-items: center;
`,[n(`children-placeholder`,`
 height: var(--n-rail-height);
 display: flex;
 flex-direction: column;
 overflow: hidden;
 pointer-events: none;
 visibility: hidden;
 `),n(`rail-placeholder`,`
 display: flex;
 flex-wrap: none;
 `),n(`button-placeholder`,`
 width: calc(1.75 * var(--n-rail-height));
 height: var(--n-rail-height);
 `),r(`base-loading`,`
 position: absolute;
 top: 50%;
 left: 50%;
 transform: translateX(-50%) translateY(-50%);
 font-size: calc(var(--n-button-width) - 4px);
 color: var(--n-loading-color);
 transition: color .3s var(--n-bezier);
 `,[a({left:`50%`,top:`50%`,originalTransform:`translateX(-50%) translateY(-50%)`})]),n(`checked, unchecked`,`
 transition: color .3s var(--n-bezier);
 color: var(--n-text-color);
 box-sizing: border-box;
 position: absolute;
 white-space: nowrap;
 top: 0;
 bottom: 0;
 display: flex;
 align-items: center;
 line-height: 1;
 `),n(`checked`,`
 right: 0;
 padding-right: calc(1.25 * var(--n-rail-height) - var(--n-offset));
 `),n(`unchecked`,`
 left: 0;
 justify-content: flex-end;
 padding-left: calc(1.25 * var(--n-rail-height) - var(--n-offset));
 `),t(`&:focus`,[n(`rail`,`
 box-shadow: var(--n-box-shadow-focus);
 `)]),j(`round`,[n(`rail`,`border-radius: calc(var(--n-rail-height) / 2);`,[n(`button`,`border-radius: calc(var(--n-button-height) / 2);`)])]),X(`disabled`,[X(`icon`,[j(`rubber-band`,[j(`pressed`,[n(`rail`,[n(`button`,`max-width: var(--n-button-width-pressed);`)])]),n(`rail`,[t(`&:active`,[n(`button`,`max-width: var(--n-button-width-pressed);`)])]),j(`active`,[j(`pressed`,[n(`rail`,[n(`button`,`left: calc(100% - var(--n-offset) - var(--n-button-width-pressed));`)])]),n(`rail`,[t(`&:active`,[n(`button`,`left: calc(100% - var(--n-offset) - var(--n-button-width-pressed));`)])])])])])]),j(`active`,[n(`rail`,[n(`button`,`left: calc(100% - var(--n-button-width) - var(--n-offset))`)])]),n(`rail`,`
 overflow: hidden;
 height: var(--n-rail-height);
 min-width: var(--n-rail-width);
 border-radius: var(--n-rail-border-radius);
 cursor: pointer;
 position: relative;
 transition:
 opacity .3s var(--n-bezier),
 background .3s var(--n-bezier),
 box-shadow .3s var(--n-bezier);
 background-color: var(--n-rail-color);
 `,[n(`button-icon`,`
 color: var(--n-icon-color);
 transition: color .3s var(--n-bezier);
 font-size: calc(var(--n-button-height) - 4px);
 position: absolute;
 left: 0;
 right: 0;
 top: 0;
 bottom: 0;
 display: flex;
 justify-content: center;
 align-items: center;
 line-height: 1;
 `,[a()]),n(`button`,`
 align-items: center; 
 top: var(--n-offset);
 left: var(--n-offset);
 height: var(--n-button-height);
 width: var(--n-button-width-pressed);
 max-width: var(--n-button-width);
 border-radius: var(--n-button-border-radius);
 background-color: var(--n-button-color);
 box-shadow: var(--n-button-box-shadow);
 box-sizing: border-box;
 cursor: inherit;
 content: "";
 position: absolute;
 transition:
 background-color .3s var(--n-bezier),
 left .3s var(--n-bezier),
 opacity .3s var(--n-bezier),
 max-width .3s var(--n-bezier),
 box-shadow .3s var(--n-bezier);
 `)]),j(`active`,[n(`rail`,`background-color: var(--n-rail-color-active);`)]),j(`loading`,[n(`rail`,`
 cursor: wait;
 `)]),j(`disabled`,[n(`rail`,`
 cursor: not-allowed;
 opacity: .5;
 `)])]),ie=[`aria-checked`,`tabindex`,`onClick`,`onFocus`,`onBlur`,`onKeyup`,`onKeydown`],ae={...P.props,size:String,value:{type:[String,Number,Boolean],default:void 0},loading:Boolean,defaultValue:{type:[String,Number,Boolean],default:!1},disabled:{type:Boolean,default:void 0},round:{type:Boolean,default:!0},"onUpdate:value":[Function,Array],onUpdateValue:[Function,Array],checkedValue:{type:[String,Number,Boolean],default:!0},uncheckedValue:{type:[String,Number,Boolean],default:!1},railStyle:Function,rubberBand:{type:Boolean,default:!0},spinProps:Object,onChange:[Function,Array]},Q,oe=e({name:`Switch`,props:ae,slots:Object,setup(e){Q===void 0&&(Q=typeof CSS<`u`?CSS.supports!==void 0&&CSS.supports(`width`,`max(1px)`):!0);let{mergedClsPrefixRef:t,inlineThemeDisabled:n,mergedComponentPropsRef:r}=u(e),I=P(`Switch`,`-switch`,re,M,e,t),L=ne(e,{mergedSize(t){return e.size===void 0?t?t.mergedSize.value:r?.value?.Switch?.size||`medium`:e.size}}),{mergedSizeRef:R,mergedDisabledRef:c}=L,A=k(e.defaultValue),V=h(e,`value`),Y=i(V,A),_=o(()=>Y.value===e.checkedValue),m=k(!1),d=k(!1),f=o(()=>{let{railStyle:t}=e;if(t)return t({focused:d.value,checked:_.value})});function p(t){let{"onUpdate:value":n,onChange:r,onUpdateValue:I}=e,{nTriggerFormInput:o,nTriggerFormChange:R}=L;n&&S(n,t),I&&S(I,t),r&&S(r,t),A.value=t,o(),R()}let y=o(()=>{let{value:e}=R,{self:{opacityDisabled:t,railColor:n,railColorActive:r,buttonBoxShadow:L,buttonColor:o,boxShadowFocus:c,loadingColor:A,textColor:V,iconColor:Y,[Z(`buttonHeight`,e)]:_,[Z(`buttonWidth`,e)]:k,[Z(`buttonWidthPressed`,e)]:m,[Z(`railHeight`,e)]:h,[Z(`railWidth`,e)]:d,[Z(`railBorderRadius`,e)]:f,[Z(`buttonBorderRadius`,e)]:p},common:{cubicBezierEaseInOut:y}}=I.value,b,K,v;return Q?(b=`calc((${h} - ${_}) / 2)`,K=`max(${h}, ${_})`,v=`max(${d}, calc(${d} + ${_} - ${h}))`):(b=T((O(h)-O(_))/2),K=T(Math.max(O(h),O(_))),v=O(h)>O(_)?d:T(O(d)+O(_)-O(h))),{"--n-bezier":y,"--n-button-border-radius":p,"--n-button-box-shadow":L,"--n-button-color":o,"--n-button-width":k,"--n-button-width-pressed":m,"--n-button-height":_,"--n-height":K,"--n-offset":b,"--n-opacity-disabled":t,"--n-rail-border-radius":f,"--n-rail-color":n,"--n-rail-color-active":r,"--n-rail-height":h,"--n-rail-width":d,"--n-width":v,"--n-box-shadow-focus":c,"--n-loading-color":A,"--n-text-color":V,"--n-icon-color":Y}}),b=n?D(`switch`,o(()=>R.value[0]),y,e):void 0;return{handleClick:function(){e.loading||c.value||(Y.value===e.checkedValue?p(e.uncheckedValue):p(e.checkedValue))},handleBlur:function(){d.value=!1,function(){let{nTriggerFormBlur:e}=L;e()}(),m.value=!1},handleFocus:function(){d.value=!0,function(){let{nTriggerFormFocus:e}=L;e()}()},handleKeyup:function(t){e.loading||c.value||t.key===` `&&(Y.value===e.checkedValue?p(e.uncheckedValue):p(e.checkedValue),m.value=!1)},handleKeydown:function(t){e.loading||c.value||t.key===` `&&(t.preventDefault(),m.value=!0)},mergedRailStyle:f,pressed:m,mergedClsPrefix:t,mergedValue:Y,checked:_,mergedDisabled:c,cssVars:n?void 0:y,themeClass:b?.themeClass,onRender:b?.onRender}},render(){let{mergedClsPrefix:e,mergedDisabled:t,checked:n,mergedRailStyle:r,onRender:L,$slots:o}=this;L?.();let{checked:c,unchecked:A,icon:V,"checked-icon":_,"unchecked-icon":k}=o,m=!(G(V)&&G(_)&&G(k));return b(),R(`div`,{role:`switch`,"aria-checked":n,class:N([`${e}-switch`,this.themeClass,m&&`${e}-switch--icon`,n&&`${e}-switch--active`,t&&`${e}-switch--disabled`,this.round&&`${e}-switch--round`,this.loading&&`${e}-switch--loading`,this.pressed&&`${e}-switch--pressed`,this.rubberBand&&`${e}-switch--rubber-band`]),tabindex:this.mergedDisabled?void 0:0,style:U(this.cssVars),onClick:this.handleClick,onFocus:this.handleFocus,onBlur:this.handleBlur,onKeyup:this.handleKeyup,onKeydown:this.handleKeydown},[F(`div`,{class:N(`${e}-switch__rail`),"aria-hidden":`true`,style:U(r)},[B(()=>x(c,t=>x(A,n=>t||n?(b(),R(`div`,{key:4,"aria-hidden":!0,class:N(`${e}-switch__children-placeholder`)},[F(`div`,{class:N(`${e}-switch__rail-placeholder`)},[F(`div`,{class:N(`${e}-switch__button-placeholder`)},null,2),B(()=>t)],2),F(`div`,{class:N(`${e}-switch__rail-placeholder`)},[F(`div`,{class:N(`${e}-switch__button-placeholder`)},null,2),B(()=>n)],2)],2)):null))),F(`div`,{class:N(`${e}-switch__button`)},[B(()=>x(V,t=>x(_,n=>x(k,r=>(b(),I(te,null,{default:()=>this.loading?(b(),I(W,Y({key:`loading`,clsPrefix:e,strokeWidth:20},this.spinProps),null,16,[`clsPrefix`])):this.checked&&(n||t)?(b(),R(`div`,{class:N(`${e}-switch__button-icon`),key:n?`checked-icon`:`icon`},[B(()=>n||t)],2)):!this.checked&&(r||t)?(b(),R(`div`,{class:N(`${e}-switch__button-icon`),key:r?`unchecked-icon`:`icon`},[B(()=>r||t)],2)):null},1024)))))),B(()=>x(c,t=>t&&(b(),R(`div`,{key:`checked`,class:N(`${e}-switch__checked`)},[B(()=>t)],2)))),B(()=>x(A,t=>t&&(b(),R(`div`,{key:`unchecked`,class:N(`${e}-switch__unchecked`)},[B(()=>t)],2))))],2)],6)],46,ie)}}),se={class:`ad-page`},ce={class:`ad-page-head`},le={class:`ad-head-actions`},ue={key:0,class:`ad-tag warn`},de=[`disabled`],et={key:0,class:`ad-error-block`},tt={key:1,class:`ad-panel ad-loading-panel`},nt={class:`ad-panel`},rt={class:`ad-panel-head`},it={class:`ad-settings-form`},at={class:`ad-setting-row`},ot={class:`ad-setting-control`},st={class:`ad-setting-row`},ct={class:`ad-setting-control`},lt={class:`ad-setting-hint`},ut={class:`ad-setting-row`},dt={class:`ad-setting-control inline`},en={class:`ad-setting-hint`},tn={class:`ad-panel-foot ad-settings-foot`},$={class:`ad-dim`},nn=[`disabled`],rn=[`disabled`],an={key:0,class:`spinner`},on={class:`ad-panel ad-mt`},sn={class:`ad-panel-head`},cn={class:`ad-kv-grid`},ln={class:`mono`},un={__name:`AdminSettings`,setup(e){let t=k(!0),n=k(``),r=k(!1),I=k(null),Y=f({serverName:``,imageCacheLimitMB:256,scanOnStart:!1}),h=o(()=>{let e=I.value;return e?{serverName:e.serverName||``,imageCacheLimitMB:Number(e.imageCacheLimitMB||0),scanOnStart:!!e.scanOnStart}:null}),i=o(()=>{let e=h.value;return e?Y.serverName!==e.serverName||Number(Y.imageCacheLimitMB)!==e.imageCacheLimitMB||!!Y.scanOnStart!==e.scanOnStart:!1});function U(){h.value&&Object.assign(Y,h.value)}function X(){return!i.value||window.confirm(`有未保存的设置，确定放弃这些修改吗？`)}p(e=>e.name===`login`||X());async function j(){if(X()){t.value=!0,n.value=``;try{let e=await y(`/EmbyNext/Admin/Settings`);I.value=e,U()}catch(e){e&&!e.handled&&v(e),n.value=e&&e.message||`加载失败`,I.value=null}finally{t.value=!1}}}function Z(){U()}async function z(){if(!i.value||r.value||!I.value)return;let e=Y.serverName.trim();if(!e){_(`服务名称不能为空`,`error`);return}if(e.length>80){_(`服务名称不能超过 80 个字符`,`error`);return}let t=Number(Y.imageCacheLimitMB);if(!Number.isInteger(t)||t<8||t>16384)_(`图片缓存上限需为 8–16384 之间的整数（MiB）`,`error`);else{r.value=!0;try{let n=await y(`/EmbyNext/Admin/Settings`,{method:`PUT`,body:{serverName:e,imageCacheLimitMB:t,scanOnStart:!!Y.scanOnStart}});I.value=n,U(),d.server&&(d.server={...d.server,ServerName:n.serverName}),_(`设置已保存`,`success`)}catch(e){v(e)}finally{r.value=!1}}}let P=o(()=>{let e=I.value&&I.value.system||{};return I.value?[[`服务 ID`,e.serverId||`—`],[`版本`,e.version||`—`],[`监听地址`,e.address||`—`],[`数据目录`,e.dataDir||`—`],[`日志级别`,e.logLevel||`—`],[`图片缓存上限`,g(e.imageCacheLimitBytes)],[`缩略图最大边长`,`${e.imageCacheMaxDimension||0} px`],[`内存软限制`,e.memLimitBytes?g(e.memLimitBytes):`未设置`],[`扫描批量大小`,J(e.scanBatchSize)],[`媒体库数量`,J(e.libraryCount)]]:[]});return K(j),(e,o)=>(b(),R(`div`,se,[F(`header`,ce,[o[4]||(o[4]=F(`div`,null,[F(`h1`,null,`系统设置`),F(`p`,null,`管理服务名称、图片缓存和启动扫描`)],-1)),F(`div`,le,[i.value?(b(),R(`span`,ue,`有未保存的修改`)):L(``,!0),F(`button`,{class:`ad-btn`,type:`button`,disabled:t.value||r.value,onClick:j},[H(l,{name:`activity`,size:`sm`}),o[3]||(o[3]=V(` 重新加载 `,-1))],8,de)])]),n.value?(b(),R(`div`,et,[H(l,{name:`alert`,size:`lg`}),F(`div`,null,[o[5]||(o[5]=F(`strong`,null,`加载失败`,-1)),F(`p`,null,C(n.value),1)]),F(`button`,{class:`ad-btn`,type:`button`,onClick:j},`重试`)])):t.value&&!I.value?(b(),R(`div`,tt,[...o[6]||(o[6]=[F(`span`,{class:`spinner`},null,-1),V(` 正在加载设置… `,-1)])])):I.value?(b(),R(A,{key:2},[F(`section`,nt,[F(`div`,rt,[F(`h2`,null,[H(l,{name:`settings`,size:`sm`}),o[7]||(o[7]=V(` 运行时设置`,-1))]),o[8]||(o[8]=F(`span`,{class:`ad-dim`},`保存后立即写入数据库并运行生效`,-1))]),F(`div`,it,[F(`div`,at,[o[9]||(o[9]=F(`div`,{class:`ad-setting-copy`},[F(`label`,{class:`ad-setting-label`,for:`set-server-name`},`服务名称`),F(`p`,{class:`ad-setting-desc`},[V(` 显示在媒体中心标题、Emby 客户端识别名称（`),F(`code`,{class:`mono`},`/System/Info/Public`),V(`）中，1–80 个字符，立即生效并持久化。 `)])],-1)),F(`div`,ot,[H(w(E),{id:`set-server-name`,value:Y.serverName,"onUpdate:value":o[0]||(o[0]=e=>Y.serverName=e),size:`small`,maxlength:`80`,"show-count":``,placeholder:`例如：我的影院`},null,8,[`value`])])]),F(`div`,st,[o[10]||(o[10]=F(`div`,{class:`ad-setting-copy`},[F(`label`,{class:`ad-setting-label`,for:`set-cache-limit`},`图片缓存上限（MiB）`),F(`p`,{class:`ad-setting-desc`},` 缩略图磁盘缓存的最大占用，8–16384 MiB。调小后立即按最近访问时间淘汰超额缩略图，不影响影片索引。 `)],-1)),F(`div`,ct,[H(w(ee),{value:Y.imageCacheLimitMB,"onUpdate:value":o[1]||(o[1]=e=>Y.imageCacheLimitMB=e),size:`small`,min:8,max:16384,step:64,"show-button":!1,placeholder:`8–16384`},null,8,[`value`]),F(`span`,lt,`当前 `+C(w(g)(I.value.imageCacheLimitBytes)),1)])]),F(`div`,ut,[o[11]||(o[11]=F(`div`,{class:`ad-setting-copy`},[F(`span`,{class:`ad-setting-label`},`启动时自动扫描`),F(`p`,{class:`ad-setting-desc`},[V(` 开启后服务下次启动时自动触发一次全库扫描，优先于环境变量 `),F(`code`,{class:`mono`},`EMBYNEXT_SCAN_ON_START`),V(`。 `)])],-1)),F(`div`,dt,[H(w(oe),{value:Y.scanOnStart,"onUpdate:value":o[2]||(o[2]=e=>Y.scanOnStart=e),size:`small`,"aria-label":`启动时自动扫描`},null,8,[`value`]),F(`span`,en,C(Y.scanOnStart?`已开启（下次启动生效）`:`已关闭`),1)])])]),F(`div`,tn,[F(`span`,$,`可编辑字段：`+C((I.value.editable||[]).join(` / `)),1),o[12]||(o[12]=F(`span`,{class:`ad-toolbar-spacer`},null,-1)),F(`button`,{class:`ad-btn`,type:`button`,disabled:!i.value||r.value,onClick:Z},`恢复当前值`,8,nn),F(`button`,{class:`ad-btn primary`,type:`button`,disabled:r.value||!i.value,onClick:z},[r.value?(b(),R(`span`,an)):L(``,!0),V(` `+C(r.value?`保存中…`:`保存设置`),1)],8,rn)])]),F(`section`,on,[F(`div`,sn,[F(`h2`,null,[H(l,{name:`terminal`,size:`sm`}),o[13]||(o[13]=V(` 启动配置（只读）`,-1))]),o[14]||(o[14]=F(`span`,{class:`ad-dim`},`由启动参数 / 环境变量决定`,-1))]),F(`dl`,cn,[(b(!0),R(A,null,m(P.value,([e,t])=>(b(),R(`div`,{key:e,class:c([`ad-kv`,{wide:e===`数据目录`||e===`服务 ID`}])},[F(`dt`,null,C(e),1),F(`dd`,ln,C(t),1)],2))),128))]),o[15]||(o[15]=F(`div`,{class:`ad-panel-foot`},` 监听地址、数据目录、内存软限制（GOMEMLIMIT）、扫描批量与媒体库根目录由服务启动参数 / 环境变量控制，不在后台修改；修改后重启服务生效。 `,-1))])],64)):L(``,!0)]))}};export{un as default};