import{$,A,Ct as q,E,F as i,G as a,H,I as s,K,P,R as u,U as e,Y,_t as j,bt as M,dt as h,it as g,pt as w,rt as v,ut as b,y}from"./index-Bt8JZUEl.js";import{G as x,J as t,K as n,Y as r,Z,_,p,r as O}from"./use-memo-Ch30V-DO.js";import{A as k,C,D,F,I,N,R,S,g as ee,i as L,m,r as z,u as B}from"./browser-p-4UmtDH.js";import{i as V}from"./Input-D_lyK-1W.js";import{m as te,p as J}from"./Pagination-Bv0s76A4.js";import{C as U,S as W,a as G,c,l,o,s as f,t as X,v as T,y as Q}from"./event-DmZQm7F8.js";import{n as ne,r as re}from"./Modal-gqwc9hSW.js";import{n as ie,r as ae}from"./light-BWNWbgRn.js";var oe=[`onMouseenter`,`onMouseleave`,`onMousedown`],se={key:1,role:`none`},ce=e({name:`NDrawerContent`,inheritAttrs:!1,props:{blockScroll:Boolean,show:{type:Boolean,default:void 0},displayDirective:{type:String,required:!0},placement:{type:String,required:!0},contentClass:String,contentStyle:[Object,String],nativeScrollbar:{type:Boolean,required:!0},scrollbarProps:Object,trapFocus:{type:Boolean,default:!0},autoFocus:{type:Boolean,default:!0},showMask:{type:[Boolean,String],required:!0},maxWidth:Number,maxHeight:Number,minWidth:Number,minHeight:Number,resizable:Boolean,onClickoutside:Function,onAfterLeave:Function,onAfterEnter:Function,onEsc:Function},setup(e){let t=j(!!e.show),n=j(null),r=K(U),i=0,a=``,H=null,s=j(!1),u=j(!1),Y=P(()=>e.placement===`top`||e.placement===`bottom`),{mergedClsPrefixRef:M,mergedRtlRef:w}=R(e),v=ee(`Drawer`,w,M),y=C,x=e=>{u.value=!0,i=Y.value?e.clientY:e.clientX,a=document.body.style.cursor,document.body.style.cursor=Y.value?`ns-resize`:`ew-resize`,document.body.addEventListener(`mousemove`,k),document.body.addEventListener(`mouseleave`,y),document.body.addEventListener(`mouseup`,C)},A=()=>{H!==null&&(window.clearTimeout(H),H=null),u.value?s.value=!0:H=window.setTimeout(()=>{s.value=!0},300)},q=()=>{H!==null&&(window.clearTimeout(H),H=null),s.value=!1},{doUpdateHeight:Z,doUpdateWidth:_}=r,p=t=>{let{maxWidth:n}=e;if(n&&t>n)return n;let{minWidth:r}=e;return r&&t<r?r:t},O=t=>{let{maxHeight:n}=e;if(n&&t>n)return n;let{minHeight:r}=e;return r&&t<r?r:t};function k(t){if(u.value){if(Y.value){let r=n.value?.offsetHeight||0,a=i-t.clientY;r+=e.placement===`bottom`?a:-a,r=O(r),Z(r),i=t.clientY}else{let r=n.value?.offsetWidth||0,a=i-t.clientX;r+=e.placement===`right`?a:-a,r=p(r),_(r),i=t.clientX}}}function C(){u.value&&(i=0,u.value=!1,document.body.style.cursor=a,document.body.removeEventListener(`mousemove`,k),document.body.removeEventListener(`mouseup`,C),document.body.removeEventListener(`mouseleave`,y))}h(()=>{e.show&&(t.value=!0)}),b(()=>e.show,e=>{e||C()}),$(()=>{C()});let D=P(()=>{let{show:t}=e,n=[[E,t]];return e.showMask||n.push([l,e.onClickoutside,void 0,{capture:!0}]),n});return re(P(()=>e.blockScroll&&t.value)),g(W,n),g(T,null),g(Q,null),{bodyRef:n,rtlEnabled:v,mergedClsPrefix:r.mergedClsPrefixRef,isMounted:r.isMountedRef,mergedTheme:r.mergedThemeRef,displayed:t,transitionName:P(()=>({right:`slide-in-from-right-transition`,left:`slide-in-from-left-transition`,top:`slide-in-from-top-transition`,bottom:`slide-in-from-bottom-transition`})[e.placement]),handleAfterLeave:function(){t.value=!1,e.onAfterLeave?.()},bodyDirectives:D,handleMousedownResizeTrigger:x,handleMouseenterResizeTrigger:A,handleMouseleaveResizeTrigger:q,isDragging:u,isHoverOnResizeTrigger:s}},render(){let{$slots:e,mergedClsPrefix:t}=this;return this.displayDirective===`show`||this.displayed||this.show?w((v(),u(`div`,se,[(v(),s(o,{disabled:!this.showMask||!this.trapFocus,active:this.show,autoFocus:this.autoFocus,onEsc:this.onEsc},{default:()=>(v(),s(y,{name:this.transitionName,appear:this.isMounted,onAfterEnter:this.onAfterEnter,onAfterLeave:this.handleAfterLeave},{default:()=>w(a(`div`,Y(this.$attrs,{role:`dialog`,ref:`bodyRef`,"aria-modal":`true`,class:[`${t}-drawer`,this.rtlEnabled&&`${t}-drawer--rtl`,`${t}-drawer--${this.placement}-placement`,this.isDragging&&`${t}-drawer--unselectable`,this.nativeScrollbar&&`${t}-drawer--native-scrollbar`]}),[this.resizable?(v(),u(`div`,{key:2,class:N([`${t}-drawer__resize-trigger`,(this.isDragging||this.isHoverOnResizeTrigger)&&`${t}-drawer__resize-trigger--hover`]),onMouseenter:this.handleMouseenterResizeTrigger,onMouseleave:this.handleMouseleaveResizeTrigger,onMousedown:this.handleMousedownResizeTrigger},null,42,oe)):null,this.nativeScrollbar?(v(),u(`div`,{key:3,class:N([`${t}-drawer-content-wrapper`,this.contentClass]),style:q(this.contentStyle),role:`none`},[I(()=>e.default?.())],6)):(v(),s(B,Y({key:4},this.scrollbarProps,{contentStyle:this.contentStyle,contentClass:[`${t}-drawer-content-wrapper`,this.contentClass],theme:this.mergedTheme.peers.Scrollbar,themeOverrides:this.mergedTheme.peerOverrides.Scrollbar}),F(e),1040,[`contentStyle`,`contentClass`,`theme`,`themeOverrides`]))]),this.bodyDirectives)},1032,[`name`,`appear`,`onAfterEnter`,`onAfterLeave`]))},1032,[`disabled`,`active`,`autoFocus`,`onEsc`]))])),[[E,this.displayDirective===`if`||this.displayed||this.show]]):null}}),{cubicBezierEaseIn:le,cubicBezierEaseOut:ue}=p,{cubicBezierEaseIn:de,cubicBezierEaseOut:et}=p,{cubicBezierEaseIn:tt,cubicBezierEaseOut:d}=p,{cubicBezierEaseIn:nt,cubicBezierEaseOut:rt}=p,it=x([n(`drawer`,`
 word-break: break-word;
 line-height: var(--n-line-height);
 position: absolute;
 pointer-events: all;
 box-shadow: var(--n-box-shadow);
 transition:
 background-color .3s var(--n-bezier),
 color .3s var(--n-bezier);
 background-color: var(--n-color);
 color: var(--n-text-color);
 box-sizing: border-box;
 `,[function({duration:e=`0.3s`,leaveDuration:t=`0.2s`,name:n=`slide-in-from-right`}={}){return[x(`&.${n}-transition-leave-active`,{transition:`transform ${t} ${tt}`}),x(`&.${n}-transition-enter-active`,{transition:`transform ${e} ${d}`}),x(`&.${n}-transition-enter-to`,{transform:`translateX(0)`}),x(`&.${n}-transition-enter-from`,{transform:`translateX(100%)`}),x(`&.${n}-transition-leave-from`,{transform:`translateX(0)`}),x(`&.${n}-transition-leave-to`,{transform:`translateX(100%)`})]}(),function({duration:e=`0.3s`,leaveDuration:t=`0.2s`,name:n=`slide-in-from-left`}={}){return[x(`&.${n}-transition-leave-active`,{transition:`transform ${t} ${de}`}),x(`&.${n}-transition-enter-active`,{transition:`transform ${e} ${et}`}),x(`&.${n}-transition-enter-to`,{transform:`translateX(0)`}),x(`&.${n}-transition-enter-from`,{transform:`translateX(-100%)`}),x(`&.${n}-transition-leave-from`,{transform:`translateX(0)`}),x(`&.${n}-transition-leave-to`,{transform:`translateX(-100%)`})]}(),function({duration:e=`0.3s`,leaveDuration:t=`0.2s`,name:n=`slide-in-from-top`}={}){return[x(`&.${n}-transition-leave-active`,{transition:`transform ${t} ${nt}`}),x(`&.${n}-transition-enter-active`,{transition:`transform ${e} ${rt}`}),x(`&.${n}-transition-enter-to`,{transform:`translateY(0)`}),x(`&.${n}-transition-enter-from`,{transform:`translateY(-100%)`}),x(`&.${n}-transition-leave-from`,{transform:`translateY(0)`}),x(`&.${n}-transition-leave-to`,{transform:`translateY(-100%)`})]}(),function({duration:e=`0.3s`,leaveDuration:t=`0.2s`,name:n=`slide-in-from-bottom`}={}){return[x(`&.${n}-transition-leave-active`,{transition:`transform ${t} ${le}`}),x(`&.${n}-transition-enter-active`,{transition:`transform ${e} ${ue}`}),x(`&.${n}-transition-enter-to`,{transform:`translateY(0)`}),x(`&.${n}-transition-enter-from`,{transform:`translateY(100%)`}),x(`&.${n}-transition-leave-from`,{transform:`translateY(0)`}),x(`&.${n}-transition-leave-to`,{transform:`translateY(100%)`})]}(),r(`unselectable`,`
 user-select: none; 
 -webkit-user-select: none;
 `),r(`native-scrollbar`,[n(`drawer-content-wrapper`,`
 overflow: auto;
 height: 100%;
 `)]),t(`resize-trigger`,`
 position: absolute;
 background-color: #0000;
 transition: background-color .3s var(--n-bezier);
 `,[r(`hover`,`
 background-color: var(--n-resize-trigger-color-hover);
 `)]),n(`drawer-content-wrapper`,`
 box-sizing: border-box;
 `),n(`drawer-content`,`
 height: 100%;
 display: flex;
 flex-direction: column;
 `,[r(`native-scrollbar`,[n(`drawer-body-content-wrapper`,`
 height: 100%;
 overflow: auto;
 `)]),n(`drawer-body`,`
 flex: 1 0 0;
 overflow: hidden;
 `),n(`drawer-body-content-wrapper`,`
 box-sizing: border-box;
 padding: var(--n-body-padding);
 `),n(`drawer-header`,`
 font-weight: var(--n-title-font-weight);
 line-height: 1;
 font-size: var(--n-title-font-size);
 color: var(--n-title-text-color);
 padding: var(--n-header-padding);
 transition: border .3s var(--n-bezier);
 border-bottom: 1px solid var(--n-divider-color);
 border-bottom: var(--n-header-border-bottom);
 display: flex;
 justify-content: space-between;
 align-items: center;
 `,[t(`main`,`
 flex: 1;
 `),t(`close`,`
 margin-left: 6px;
 transition:
 background-color .3s var(--n-bezier),
 color .3s var(--n-bezier);
 `)]),n(`drawer-footer`,`
 display: flex;
 justify-content: flex-end;
 border-top: var(--n-footer-border-top);
 transition: border .3s var(--n-bezier);
 padding: var(--n-footer-padding);
 `)]),r(`right-placement`,`
 top: 0;
 bottom: 0;
 right: 0;
 border-top-left-radius: var(--n-border-radius);
 border-bottom-left-radius: var(--n-border-radius);
 `,[t(`resize-trigger`,`
 width: 3px;
 height: 100%;
 top: 0;
 left: 0;
 transform: translateX(-1.5px);
 cursor: ew-resize;
 `)]),r(`left-placement`,`
 top: 0;
 bottom: 0;
 left: 0;
 border-top-right-radius: var(--n-border-radius);
 border-bottom-right-radius: var(--n-border-radius);
 `,[t(`resize-trigger`,`
 width: 3px;
 height: 100%;
 top: 0;
 right: 0;
 transform: translateX(1.5px);
 cursor: ew-resize;
 `)]),r(`top-placement`,`
 top: 0;
 left: 0;
 right: 0;
 border-bottom-left-radius: var(--n-border-radius);
 border-bottom-right-radius: var(--n-border-radius);
 `,[t(`resize-trigger`,`
 width: 100%;
 height: 3px;
 bottom: 0;
 left: 0;
 transform: translateY(1.5px);
 cursor: ns-resize;
 `)]),r(`bottom-placement`,`
 left: 0;
 bottom: 0;
 right: 0;
 border-top-left-radius: var(--n-border-radius);
 border-top-right-radius: var(--n-border-radius);
 `,[t(`resize-trigger`,`
 width: 100%;
 height: 3px;
 top: 0;
 left: 0;
 transform: translateY(-1.5px);
 cursor: ns-resize;
 `)])]),x(`body`,[x(`>`,[n(`drawer-container`,`
 position: fixed;
 `)])]),n(`drawer-container`,`
 position: relative;
 position: absolute;
 left: 0;
 right: 0;
 top: 0;
 bottom: 0;
 pointer-events: none;
 `,[x(`> *`,`
 pointer-events: all;
 `)]),n(`drawer-mask`,`
 background-color: rgba(0, 0, 0, .3);
 position: absolute;
 left: 0;
 right: 0;
 top: 0;
 bottom: 0;
 `,[r(`invisible`,`
 background-color: rgba(0, 0, 0, 0)
 `),m({enterDuration:`0.2s`,leaveDuration:`0.2s`,enterCubicBezier:`var(--n-bezier-in)`,leaveCubicBezier:`var(--n-bezier-out)`})])]),at=[`onClick`],ot={...O.props,show:Boolean,width:[Number,String],height:[Number,String],placement:{type:String,default:`right`},maskClosable:{type:Boolean,default:!0},showMask:{type:[Boolean,String],default:!0},to:[String,Object],displayDirective:{type:String,default:`if`},nativeScrollbar:{type:Boolean,default:!0},zIndex:Number,onMaskClick:Function,scrollbarProps:Object,contentClass:String,contentStyle:[Object,String],trapFocus:{type:Boolean,default:!0},onEsc:Function,autoFocus:{type:Boolean,default:!0},closeOnEsc:{type:Boolean,default:!0},blockScroll:{type:Boolean,default:!0},maxWidth:Number,maxHeight:Number,minWidth:Number,minHeight:Number,resizable:Boolean,defaultWidth:{type:[Number,String],default:251},defaultHeight:{type:[Number,String],default:251},onUpdateWidth:[Function,Array],onUpdateHeight:[Function,Array],"onUpdate:width":[Function,Array],"onUpdate:height":[Function,Array],"onUpdate:show":[Function,Array],onUpdateShow:[Function,Array],onAfterEnter:Function,onAfterLeave:Function,drawerStyle:[String,Object],drawerClass:String,target:null,onShow:Function,onHide:Function},st=e({name:`Drawer`,inheritAttrs:!1,props:ot,setup(e){let{mergedClsPrefixRef:t,namespaceRef:n,inlineThemeDisabled:r}=R(e),i=C(),a=O(`Drawer`,`-drawer`,it,ae,e,t),H=j(e.defaultWidth),s=j(e.defaultHeight),K=V(M(e,`width`),H),u=V(M(e,`height`),s),$=P(()=>{let{placement:t}=e;return t===`top`||t===`bottom`?``:J(K.value)}),Y=P(()=>{let{placement:t}=e;return t===`left`||t===`right`?``:J(u.value)}),h=t=>{let{onUpdateWidth:n,"onUpdate:width":r}=e;n&&S(n,t),r&&S(r,t),H.value=t},w=t=>{let{onUpdateHeight:n,"onUpdate:width":r}=e;n&&S(n,t),r&&S(r,t),s.value=t},v=P(()=>[{width:$.value,height:Y.value},e.drawerStyle||``]);function b(t){let{onMaskClick:n,maskClosable:r}=e;r&&x(!1),n&&n(t)}let y=ne();function x(t){let{onHide:n,onUpdateShow:r,"onUpdate:show":i}=e;r&&S(r,t),i&&S(i,t),n&&!t&&S(n,t)}g(U,{isMountedRef:i,mergedThemeRef:a,mergedClsPrefixRef:t,doUpdateShow:x,doUpdateHeight:w,doUpdateWidth:h});let A=P(()=>{let{common:{cubicBezierEaseInOut:e,cubicBezierEaseIn:t,cubicBezierEaseOut:n},self:{color:r,textColor:i,boxShadow:H,lineHeight:s,headerPadding:K,footerPadding:P,borderRadius:u,bodyPadding:$,titleFontSize:Y,titleTextColor:j,titleFontWeight:M,headerBorderBottom:h,footerBorderTop:g,closeIconColor:w,closeIconColorHover:v,closeIconColorPressed:b,closeColorHover:y,closeColorPressed:x,closeIconSize:A,closeSize:q,closeBorderRadius:E,resizableTriggerColorHover:Z}}=a.value;return{"--n-line-height":s,"--n-color":r,"--n-border-radius":u,"--n-text-color":i,"--n-box-shadow":H,"--n-bezier":e,"--n-bezier-out":n,"--n-bezier-in":t,"--n-header-padding":K,"--n-body-padding":$,"--n-footer-padding":P,"--n-title-text-color":j,"--n-title-font-size":Y,"--n-title-font-weight":M,"--n-header-border-bottom":h,"--n-footer-border-top":g,"--n-close-icon-color":w,"--n-close-icon-color-hover":v,"--n-close-icon-color-pressed":b,"--n-close-size":q,"--n-close-color-hover":y,"--n-close-color-pressed":x,"--n-close-icon-size":A,"--n-close-border-radius":E,"--n-resize-trigger-color-hover":Z}}),q=r?D(`drawer`,void 0,A,e):void 0;return{mergedClsPrefix:t,namespace:n,mergedBodyStyle:v,handleOutsideClick:function(e){b(e)},handleMaskClick:b,handleEsc:function(t){e.onEsc?.(),e.show&&e.closeOnEsc&&X(t)&&(y.value||x(!1))},mergedTheme:a,cssVars:r?void 0:A,themeClass:q?.themeClass,onRender:q?.onRender,isMounted:i}},render(){let{mergedClsPrefix:e}=this;return v(),s(f,{to:this.to,show:this.show},{default:()=>(this.onRender?.(),w((v(),u(`div`,{class:N([`${e}-drawer-container`,this.namespace,this.themeClass]),style:q(this.cssVars),role:`none`},[this.showMask?(v(),s(y,{key:0,name:`fade-in-transition`,appear:this.isMounted},{default:()=>this.show?(v(),u(`div`,{key:1,"aria-hidden":!0,class:N([`${e}-drawer-mask`,this.showMask===`transparent`&&`${e}-drawer-mask--invisible`]),onClick:this.handleMaskClick},null,10,at)):null},1032,[`appear`])):I(()=>null),(v(),s(ce,Y(this.$attrs,{class:[this.drawerClass,this.$attrs.class],style:[this.mergedBodyStyle,this.$attrs.style],blockScroll:this.blockScroll,contentStyle:this.contentStyle,contentClass:this.contentClass,placement:this.placement,scrollbarProps:this.scrollbarProps,show:this.show,displayDirective:this.displayDirective,nativeScrollbar:this.nativeScrollbar,onAfterEnter:this.onAfterEnter,onAfterLeave:this.onAfterLeave,trapFocus:this.trapFocus,autoFocus:this.autoFocus,resizable:this.resizable,maxHeight:this.maxHeight,minHeight:this.minHeight,maxWidth:this.maxWidth,minWidth:this.minWidth,showMask:this.showMask,onEsc:this.handleEsc,onClickoutside:this.handleOutsideClick}),F(this.$slots),1040,[`class`,`style`,`blockScroll`,`contentStyle`,`contentClass`,`placement`,`scrollbarProps`,`show`,`displayDirective`,`nativeScrollbar`,`onAfterEnter`,`onAfterLeave`,`trapFocus`,`autoFocus`,`resizable`,`maxHeight`,`minHeight`,`maxWidth`,`minWidth`,`showMask`,`onEsc`,`onClickoutside`]))],6)),[[c,{zIndex:this.zIndex,enabled:this.show}]]))},1032,[`to`,`show`])}}),ct=e({name:`DrawerContent`,props:{title:String,headerClass:String,headerStyle:[Object,String],footerClass:String,footerStyle:[Object,String],bodyClass:String,bodyStyle:[Object,String],bodyContentClass:String,bodyContentStyle:[Object,String],nativeScrollbar:{type:Boolean,default:!0},scrollbarProps:Object,closable:Boolean},slots:Object,setup(){let e=K(U,null);e||_(`drawer-content`,"`n-drawer-content` must be placed inside `n-drawer`.");let{doUpdateShow:t}=e;return{handleCloseClick:function(){t(!1)},mergedTheme:e.mergedThemeRef,mergedClsPrefix:e.mergedClsPrefixRef}},render(){let{title:e,mergedClsPrefix:t,nativeScrollbar:n,mergedTheme:r,bodyClass:a,bodyStyle:H,bodyContentClass:K,bodyContentStyle:P,headerClass:$,headerStyle:j,footerClass:M,footerStyle:h,scrollbarProps:g,closable:w,$slots:b}=this;return v(),u(`div`,{role:`none`,class:N([`${t}-drawer-content`,n&&`${t}-drawer-content--native-scrollbar`])},[b.header||e||w?(v(),u(`div`,{key:0,class:N([`${t}-drawer-header`,$]),style:q(j),role:`none`},[i(`div`,{class:N(`${t}-drawer-header__main`),role:`heading`,"aria-level":`1`},[b.header===void 0?(v(),u(A,{key:1},[I(()=>e)],64)):(v(),u(A,{key:0},[I(()=>b.header())],64))],2),I(()=>w&&(v(),s(G,{onClick:this.handleCloseClick,clsPrefix:t,class:N(`${t}-drawer-header__close`),absolute:!0},null,8,[`onClick`,`clsPrefix`,`class`])))],6)):I(()=>null),n?(v(),u(`div`,{key:2,class:N([`${t}-drawer-body`,a]),style:q(H),role:`none`},[i(`div`,{class:N([`${t}-drawer-body-content-wrapper`,K]),style:q(P),role:`none`},[I(()=>b.default?.())],6)],6)):(v(),s(B,Y({key:3,themeOverrides:r.peerOverrides.Scrollbar,theme:r.peers.Scrollbar},g,{class:`${t}-drawer-body`,contentClass:[`${t}-drawer-body-content-wrapper`,K],contentStyle:P}),F(b),1040,[`themeOverrides`,`theme`,`class`,`contentClass`,`contentStyle`])),b.footer?(v(),u(`div`,{key:4,class:N([`${t}-drawer-footer`,M]),style:q(h),role:`none`},[I(()=>b.footer())],6)):I(()=>null)],2)}}),lt=x([x(`@keyframes spin-rotate`,`
 from {
 transform: rotate(0);
 }
 to {
 transform: rotate(360deg);
 }
 `),n(`spin-container`,`
 position: relative;
 `,[n(`spin-body`,`
 position: absolute;
 top: 50%;
 left: 50%;
 transform: translateX(-50%) translateY(-50%);
 `,[m()])]),n(`spin-body`,`
 display: inline-flex;
 align-items: center;
 justify-content: center;
 flex-direction: column;
 `),n(`spin`,`
 display: inline-flex;
 height: var(--n-size);
 width: var(--n-size);
 font-size: var(--n-size);
 color: var(--n-color);
 `,[r(`rotate`,`
 animation: spin-rotate 2s linear infinite;
 `)]),n(`spin-description`,`
 display: inline-block;
 font-size: var(--n-font-size);
 color: var(--n-text-color);
 transition: color .3s var(--n-bezier);
 margin-top: 8px;
 `),n(`spin-content`,`
 opacity: 1;
 transition: opacity .3s var(--n-bezier);
 pointer-events: all;
 `,[r(`spinning`,`
 user-select: none;
 -webkit-user-select: none;
 pointer-events: none;
 opacity: var(--n-opacity-spinning);
 `)])]),ut={small:20,medium:18,large:16},dt={...O.props,contentClass:String,contentStyle:[Object,String],description:String,size:{type:[String,Number],default:`medium`},show:{type:Boolean,default:!0},rotate:{type:Boolean,default:!0},spinning:{type:Boolean,validator:()=>!0,default:void 0},delay:Number,...L,strokeWidth:Number},en=e({name:`Spin`,props:dt,slots:Object,setup(e){let{mergedClsPrefixRef:t,inlineThemeDisabled:n}=R(e),r=O(`Spin`,`-spin`,lt,ie,e,t),i=P(()=>{let{size:t}=e,{common:{cubicBezierEaseInOut:n},self:i}=r.value,{opacitySpinning:a,color:H,textColor:s}=i;return{"--n-bezier":n,"--n-opacity-spinning":a,"--n-size":typeof t==`number`?k(t):i[Z(`size`,t)],"--n-color":H,"--n-text-color":s}}),a=n?D(`spin`,P(()=>{let{size:t}=e;return typeof t==`number`?String(t):t[0]}),i,e):void 0,H=te(e,[`spinning`,`show`]),s=j(!1);return h(t=>{let n;if(H.value){let{delay:r}=e;if(r){n=window.setTimeout(()=>{s.value=!0},r),t(()=>{clearTimeout(n)});return}}s.value=H.value}),{mergedClsPrefix:t,active:s,mergedStrokeWidth:P(()=>{let{strokeWidth:t}=e;if(t!==void 0)return t;let{size:n}=e;return ut[typeof n==`number`?`medium`:n]}),cssVars:n?void 0:i,themeClass:a?.themeClass,onRender:a?.onRender}},render(){let{$slots:e,mergedClsPrefix:t,description:n}=this,r=e.icon&&this.rotate,a=(n||e.description)&&(v(),u(`div`,{class:N(`${t}-spin-description`)},[I(()=>n||e.description?.())],2)),K=e.icon?(v(),u(`div`,{key:1,class:N([`${t}-spin-body`,this.themeClass])},[i(`div`,{class:N([`${t}-spin`,r&&`${t}-spin--rotate`]),style:q(e.default?``:this.cssVars)},[I(()=>e.icon())],6),I(()=>a)],2)):(v(),u(`div`,{key:2,class:N([`${t}-spin-body`,this.themeClass])},[(v(),s(z,{clsPrefix:t,style:q(e.default?``:this.cssVars),stroke:this.stroke,"stroke-width":this.mergedStrokeWidth,radius:this.radius,scale:this.scale,class:N(`${t}-spin`)},null,8,[`clsPrefix`,`style`,`stroke`,`stroke-width`,`radius`,`scale`,`class`])),I(()=>a)],2));return this.onRender?.(),e.default?(v(),u(`div`,{key:3,class:N([`${t}-spin-container`,this.themeClass]),style:q(this.cssVars)},[i(`div`,{class:N([`${t}-spin-content`,this.active&&`${t}-spin-content--spinning`,this.contentClass]),style:q(this.contentStyle)},[I(()=>e.default?.())],6),H(y,{name:`fade-in-transition`},{default:()=>this.active?K:null},1024)],6)):K}});export{ct as n,st as r,en as t};