import{B,C,Ct as A,G,K as e,L as a,N,R as s,S,St as l,V,W,Z as f,_,at as m,bt as h,gt as g,i,n as v,o,rt as U,st as J,u,vt as d,wt as w,xt as T,z}from"./index-BsC_7AgC.js";import{i as E,t as O}from"./Input-AkhTE2or.js";import{t as ee}from"./InputNumber-CQXEep_7.js";import{G as t,J as n,K as r,X,Y,Z,o as R,r as I,s as te}from"./use-memo-pOnwj7Ab.js";import{D,E as ne,F,L,M,_ as c,a as H,b,k,o as j,r as K,s as q,x}from"./browser-BMU4MkOI.js";import{t as y}from"./_common-BnUKsVpJ.js";var p={name:`Switch`,common:R,self:function(e){let{primaryColor:t,opacityDisabled:n,borderRadius:r,textColor3:B}=e;return{...y,iconColor:B,textColor:`white`,loadingColor:t,opacityDisabled:n,railColor:`rgba(0, 0, 0, .14)`,railColorActive:t,buttonBoxShadow:`0 1px 4px 0 rgba(0, 0, 0, 0.3), inset 0 0 1px 0 rgba(0, 0, 0, 0.05)`,buttonColor:`#FFF`,railBorderRadiusSmall:r,railBorderRadiusMedium:r,railBorderRadiusLarge:r,buttonBorderRadiusSmall:r,buttonBorderRadiusMedium:r,buttonBorderRadiusLarge:r,boxShadowFocus:`0 0 0 2px ${te(t,{alpha:.2})}`}}},P=r(`switch`,`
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
 `,[H({left:`50%`,top:`50%`,originalTransform:`translateX(-50%) translateY(-50%)`})]),n(`checked, unchecked`,`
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
 `)]),Y(`round`,[n(`rail`,`border-radius: calc(var(--n-rail-height) / 2);`,[n(`button`,`border-radius: calc(var(--n-button-height) / 2);`)])]),X(`disabled`,[X(`icon`,[Y(`rubber-band`,[Y(`pressed`,[n(`rail`,[n(`button`,`max-width: var(--n-button-width-pressed);`)])]),n(`rail`,[t(`&:active`,[n(`button`,`max-width: var(--n-button-width-pressed);`)])]),Y(`active`,[Y(`pressed`,[n(`rail`,[n(`button`,`left: calc(100% - var(--n-offset) - var(--n-button-width-pressed));`)])]),n(`rail`,[t(`&:active`,[n(`button`,`left: calc(100% - var(--n-offset) - var(--n-button-width-pressed));`)])])])])])]),Y(`active`,[n(`rail`,[n(`button`,`left: calc(100% - var(--n-button-width) - var(--n-offset))`)])]),n(`rail`,`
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
 `,[H()]),n(`button`,`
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
 `)]),Y(`active`,[n(`rail`,`background-color: var(--n-rail-color-active);`)]),Y(`loading`,[n(`rail`,`
 cursor: wait;
 `)]),Y(`disabled`,[n(`rail`,`
 cursor: not-allowed;
 opacity: .5;
 `)])]),re=[`aria-checked`,`tabindex`,`onClick`,`onFocus`,`onBlur`,`onKeyup`,`onKeydown`],ie={...I.props,size:String,value:{type:[String,Number,Boolean],default:void 0},loading:Boolean,defaultValue:{type:[String,Number,Boolean],default:!1},disabled:{type:Boolean,default:void 0},round:{type:Boolean,default:!0},"onUpdate:value":[Function,Array],onUpdateValue:[Function,Array],checkedValue:{type:[String,Number,Boolean],default:!0},uncheckedValue:{type:[String,Number,Boolean],default:!1},railStyle:Function,rubberBand:{type:Boolean,default:!0},spinProps:Object,onChange:[Function,Array]},Q,ae=e({name:`Switch`,props:ie,slots:Object,setup(e){Q===void 0&&(Q=typeof CSS<`u`?CSS.supports!==void 0&&CSS.supports(`width`,`max(1px)`):!0);let{mergedClsPrefixRef:t,inlineThemeDisabled:n,mergedComponentPropsRef:r}=L(e),B=I(`Switch`,`-switch`,P,p,e,t),N=q(e,{mergedSize(t){return e.size===void 0?t?t.mergedSize.value:r?.value?.Switch?.size||`medium`:e.size}}),{mergedSizeRef:s,mergedDisabledRef:S}=N,l=d(e.defaultValue),V=h(e,`value`),W=E(V,l),f=a(()=>W.value===e.checkedValue),_=d(!1),m=d(!1),g=a(()=>{let{railStyle:t}=e;if(t)return t({focused:m.value,checked:f.value})});function i(t){let{"onUpdate:value":n,onChange:r,onUpdateValue:B}=e,{nTriggerFormInput:a,nTriggerFormChange:s}=N;n&&x(n,t),B&&x(B,t),r&&x(r,t),l.value=t,a(),s()}let v=a(()=>{let{value:e}=s,{self:{opacityDisabled:t,railColor:n,railColorActive:r,buttonBoxShadow:a,buttonColor:N,boxShadowFocus:S,loadingColor:l,textColor:V,iconColor:W,[Z(`buttonHeight`,e)]:f,[Z(`buttonWidth`,e)]:_,[Z(`buttonWidthPressed`,e)]:m,[Z(`railHeight`,e)]:h,[Z(`railWidth`,e)]:g,[Z(`railBorderRadius`,e)]:i,[Z(`buttonBorderRadius`,e)]:v},common:{cubicBezierEaseInOut:o}}=B.value,U,J,u;return Q?(U=`calc((${h} - ${f}) / 2)`,J=`max(${h}, ${f})`,u=`max(${g}, calc(${g} + ${f} - ${h}))`):(U=k((D(h)-D(f))/2),J=k(Math.max(D(h),D(f))),u=D(h)>D(f)?g:k(D(g)+D(f)-D(h))),{"--n-bezier":o,"--n-button-border-radius":v,"--n-button-box-shadow":a,"--n-button-color":N,"--n-button-width":_,"--n-button-width-pressed":m,"--n-button-height":f,"--n-height":J,"--n-offset":U,"--n-opacity-disabled":t,"--n-rail-border-radius":i,"--n-rail-color":n,"--n-rail-color-active":r,"--n-rail-height":h,"--n-rail-width":g,"--n-width":u,"--n-box-shadow-focus":S,"--n-loading-color":l,"--n-text-color":V,"--n-icon-color":W}}),o=n?ne(`switch`,a(()=>s.value[0]),v,e):void 0;return{handleClick:function(){e.loading||S.value||(W.value===e.checkedValue?i(e.uncheckedValue):i(e.checkedValue))},handleBlur:function(){m.value=!1,function(){let{nTriggerFormBlur:e}=N;e()}(),_.value=!1},handleFocus:function(){m.value=!0,function(){let{nTriggerFormFocus:e}=N;e()}()},handleKeyup:function(t){e.loading||S.value||t.key===` `&&(W.value===e.checkedValue?i(e.uncheckedValue):i(e.checkedValue),_.value=!1)},handleKeydown:function(t){e.loading||S.value||t.key===` `&&(t.preventDefault(),_.value=!0)},mergedRailStyle:g,pressed:_,mergedClsPrefix:t,mergedValue:W,checked:f,mergedDisabled:S,cssVars:n?void 0:v,themeClass:o?.themeClass,onRender:o?.onRender}},render(){let{mergedClsPrefix:e,mergedDisabled:t,checked:n,mergedRailStyle:r,onRender:B,$slots:a}=this;B?.();let{checked:N,unchecked:S,icon:l,"checked-icon":W,"unchecked-icon":_}=a,h=!(c(l)&&c(W)&&c(_));return m(),V(`div`,{role:`switch`,"aria-checked":n,class:M([`${e}-switch`,this.themeClass,h&&`${e}-switch--icon`,n&&`${e}-switch--active`,t&&`${e}-switch--disabled`,this.round&&`${e}-switch--round`,this.loading&&`${e}-switch--loading`,this.pressed&&`${e}-switch--pressed`,this.rubberBand&&`${e}-switch--rubber-band`]),tabindex:this.mergedDisabled?void 0:0,style:A(this.cssVars),onClick:this.handleClick,onFocus:this.handleFocus,onBlur:this.handleBlur,onKeyup:this.handleKeyup,onKeydown:this.handleKeydown},[s(`div`,{class:M(`${e}-switch__rail`),"aria-hidden":`true`,style:A(r)},[F(()=>b(N,t=>b(S,n=>t||n?(m(),V(`div`,{key:4,"aria-hidden":!0,class:M(`${e}-switch__children-placeholder`)},[s(`div`,{class:M(`${e}-switch__rail-placeholder`)},[s(`div`,{class:M(`${e}-switch__button-placeholder`)},null,2),F(()=>t)],2),s(`div`,{class:M(`${e}-switch__rail-placeholder`)},[s(`div`,{class:M(`${e}-switch__button-placeholder`)},null,2),F(()=>n)],2)],2)):null))),s(`div`,{class:M(`${e}-switch__button`)},[F(()=>b(l,t=>b(W,n=>b(_,r=>(m(),z(j,null,{default:()=>this.loading?(m(),z(K,f({key:`loading`,clsPrefix:e,strokeWidth:20},this.spinProps),null,16,[`clsPrefix`])):this.checked&&(n||t)?(m(),V(`div`,{class:M(`${e}-switch__button-icon`),key:n?`checked-icon`:`icon`},[F(()=>n||t)],2)):!this.checked&&(r||t)?(m(),V(`div`,{class:M(`${e}-switch__button-icon`),key:r?`unchecked-icon`:`icon`},[F(()=>r||t)],2)):null},1024)))))),F(()=>b(N,t=>t&&(m(),V(`div`,{key:`checked`,class:M(`${e}-switch__checked`)},[F(()=>t)],2)))),F(()=>b(S,t=>t&&(m(),V(`div`,{key:`unchecked`,class:M(`${e}-switch__unchecked`)},[F(()=>t)],2))))],2)],6)],46,re)}}),oe={class:`ad-page`},se={class:`ad-page-head`},ce={class:`ad-head-actions`},le={key:0,class:`ad-tag warn`},ue=[`disabled`],de={key:0,class:`ad-error-block`},et={key:1,class:`ad-panel ad-loading-panel`},tt={class:`ad-panel`},nt={class:`ad-panel-head`},rt={class:`ad-settings-form`},it={class:`ad-setting-row`},at={class:`ad-setting-control`},ot={class:`ad-setting-row`},st={class:`ad-setting-control`},ct={class:`ad-setting-hint`},lt={class:`ad-setting-row`},ut={class:`ad-setting-control inline`},dt={class:`ad-setting-hint`},en={class:`ad-panel-foot ad-settings-foot`},$={class:`ad-dim`},tn=[`disabled`],nn=[`disabled`],rn={key:0,class:`spinner`},an={class:`ad-panel ad-mt`},on={class:`ad-panel-head`},sn={class:`ad-kv-grid`},cn={class:`mono`},ln={__name:`AdminSettings`,setup(e){let t=d(!0),n=d(``),r=d(!1),f=d(null),h=g({serverName:``,imageCacheLimitMB:256,scanOnStart:!1}),z=a(()=>{let e=f.value;return e?{serverName:e.serverName||``,imageCacheLimitMB:Number(e.imageCacheLimitMB),scanOnStart:!!e.scanOnStart}:null}),E=a(()=>{let e=z.value;return e?h.serverName!==e.serverName||Number(h.imageCacheLimitMB)!==e.imageCacheLimitMB||!!h.scanOnStart!==e.scanOnStart:!1});function A(e){h.serverName=e.serverName||``,h.imageCacheLimitMB=Number(e.imageCacheLimitMB||0),h.scanOnStart=!!e.scanOnStart}async function X(){t.value=!0,n.value=``;try{let e=await u(`/EmbyNext/Admin/Settings`);f.value=e,A(e)}catch(e){e&&!e.handled&&C(e),n.value=e&&e.message||`加载失败`,f.value=null}finally{t.value=!1}}function Y(){f.value&&A(f.value)}async function Z(){if(r.value||!f.value)return;let e=h.serverName.trim();if(!e){S(`服务名称不能为空`,`error`);return}if(e.length>80){S(`服务名称不能超过 80 个字符`,`error`);return}let t=Number(h.imageCacheLimitMB);if(!Number.isInteger(t)||t<8||t>16384)S(`图片缓存上限需为 8–16384 之间的整数（MiB）`,`error`);else{r.value=!0;try{let n=await u(`/EmbyNext/Admin/Settings`,{method:`PUT`,body:{serverName:e,imageCacheLimitMB:t,scanOnStart:!!h.scanOnStart}});f.value=n,A(n),_.server&&(_.server={..._.server,ServerName:n.serverName}),S(`设置已保存`,`success`)}catch(e){C(e)}finally{r.value=!1}}}let R=a(()=>{let e=f.value&&f.value.system||{};return f.value?[[`服务 ID`,e.serverId||`—`],[`版本`,e.version||`—`],[`监听地址`,e.address||`—`],[`数据目录`,e.dataDir||`—`],[`日志级别`,e.logLevel||`—`],[`图片缓存上限`,i(e.imageCacheLimitBytes)],[`缩略图最大边长`,`${e.imageCacheMaxDimension||0} px`],[`内存软限制`,e.memLimitBytes?i(e.memLimitBytes):`未设置`],[`扫描批量大小`,o(e.scanBatchSize)],[`媒体库数量`,o(e.libraryCount)]]:[]});return U(X),(e,a)=>(m(),V(`div`,oe,[s(`header`,se,[a[4]||(a[4]=s(`div`,null,[s(`h1`,null,`系统设置`),s(`p`,null,`调整立即生效的运行时设置，并查看当前启动配置概览`)],-1)),s(`div`,ce,[E.value?(m(),V(`span`,le,`有未保存的修改`)):B(``,!0),s(`button`,{class:`ad-btn`,type:`button`,disabled:t.value||r.value,onClick:X},[G(v,{name:`activity`,size:`sm`}),a[3]||(a[3]=W(` 重新加载 `,-1))],8,ue)])]),n.value?(m(),V(`div`,de,[G(v,{name:`alert`,size:`lg`}),s(`div`,null,[a[5]||(a[5]=s(`strong`,null,`加载失败`,-1)),s(`p`,null,w(n.value),1)]),s(`button`,{class:`ad-btn`,type:`button`,onClick:X},`重试`)])):t.value&&!f.value?(m(),V(`div`,et,[...a[6]||(a[6]=[s(`span`,{class:`spinner`},null,-1),W(` 正在加载设置… `,-1)])])):f.value?(m(),V(N,{key:2},[s(`section`,tt,[s(`div`,nt,[s(`h2`,null,[G(v,{name:`settings`,size:`sm`}),a[7]||(a[7]=W(` 运行时设置`,-1))]),a[8]||(a[8]=s(`span`,{class:`ad-dim`},`保存后立即写入数据库并运行生效`,-1))]),s(`div`,rt,[s(`div`,it,[a[9]||(a[9]=s(`div`,{class:`ad-setting-copy`},[s(`label`,{class:`ad-setting-label`,for:`set-server-name`},`服务名称`),s(`p`,{class:`ad-setting-desc`},[W(` 显示在媒体中心标题、Emby 客户端识别名称（`),s(`code`,{class:`mono`},`/System/Info/Public`),W(`）中，1–80 个字符，立即生效并持久化。 `)])],-1)),s(`div`,at,[G(T(O),{id:`set-server-name`,value:h.serverName,"onUpdate:value":a[0]||(a[0]=e=>h.serverName=e),size:`small`,maxlength:`80`,"show-count":``,placeholder:`例如：我的影院`},null,8,[`value`])])]),s(`div`,ot,[a[10]||(a[10]=s(`div`,{class:`ad-setting-copy`},[s(`label`,{class:`ad-setting-label`,for:`set-cache-limit`},`图片缓存上限（MiB）`),s(`p`,{class:`ad-setting-desc`},` 缩略图磁盘缓存的最大占用，8–16384 MiB。调小后立即按最近访问时间淘汰超额缩略图，不影响影片索引。 `)],-1)),s(`div`,st,[G(T(ee),{value:h.imageCacheLimitMB,"onUpdate:value":a[1]||(a[1]=e=>h.imageCacheLimitMB=e),size:`small`,min:8,max:16384,step:64,"show-button":!1,placeholder:`8–16384`},null,8,[`value`]),s(`span`,ct,`当前 `+w(T(i)(f.value.imageCacheLimitBytes)),1)])]),s(`div`,lt,[a[11]||(a[11]=s(`div`,{class:`ad-setting-copy`},[s(`span`,{class:`ad-setting-label`},`启动时自动扫描`),s(`p`,{class:`ad-setting-desc`},[W(` 开启后服务下次启动时自动触发一次全库扫描，优先于环境变量 `),s(`code`,{class:`mono`},`EMBYNEXT_SCAN_ON_START`),W(`；修改在下次启动生效。 `)])],-1)),s(`div`,ut,[G(T(ae),{value:h.scanOnStart,"onUpdate:value":a[2]||(a[2]=e=>h.scanOnStart=e),size:`small`,"aria-label":`启动时自动扫描`},null,8,[`value`]),s(`span`,dt,w(h.scanOnStart?`已开启（下次启动生效）`:`已关闭`),1)])])]),s(`div`,en,[s(`span`,$,`可编辑字段：`+w((f.value.editable||[]).join(` / `)),1),a[12]||(a[12]=s(`span`,{class:`ad-toolbar-spacer`},null,-1)),s(`button`,{class:`ad-btn`,type:`button`,disabled:!E.value||r.value,onClick:Y},`恢复当前值`,8,tn),s(`button`,{class:`ad-btn primary`,type:`button`,disabled:r.value,onClick:Z},[r.value?(m(),V(`span`,rn)):B(``,!0),W(` `+w(r.value?`保存中…`:`保存设置`),1)],8,nn)])]),s(`section`,an,[s(`div`,on,[s(`h2`,null,[G(v,{name:`terminal`,size:`sm`}),a[13]||(a[13]=W(` 启动配置（只读）`,-1))]),a[14]||(a[14]=s(`span`,{class:`ad-dim`},`由启动参数 / 环境变量决定`,-1))]),s(`dl`,sn,[(m(!0),V(N,null,J(R.value,([e,t])=>(m(),V(`div`,{key:e,class:l([`ad-kv`,{wide:e===`数据目录`||e===`服务 ID`}])},[s(`dt`,null,w(e),1),s(`dd`,cn,w(t),1)],2))),128))]),a[15]||(a[15]=s(`div`,{class:`ad-panel-foot`},` 监听地址、数据目录、内存软限制（GOMEMLIMIT）、扫描批量与媒体库根目录由服务启动参数 / 环境变量控制，不在后台修改；修改后重启服务生效。 `,-1))])],64)):B(``,!0)]))}};export{ln as default};