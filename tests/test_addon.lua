-- Mock 3.3.5 API; run from archive root: texlua tests/test_addon.lua
local now, sounds, flashes, focus, bgstatus, teams = 0, {}, 0, false, {}, {}
local frames, categories, cvars, callbacks = {}, {}, {}, {}
local assertions=0
local function check(v,label) assertions=assertions+1; assert(v,label) end
local function obj(name)
 local o={name=name,scripts={},checked=false}
 function o:SetScript(k,v) self.scripts[k]=v end
 function o:RegisterEvent(e) self.events=self.events or {}; self.events[e]=true end
 function o:CreateFontString() return obj() end
 function o:CreateTexture() local t=obj(); self.cells=self.cells or {}; self.cells[#self.cells+1]=t; return t end
 function o:SetTexture(r,g,b,a) self.rgb={r,g,b} end
 function o:Enable() self.disabled=false end
 function o:Show() self.shown=true end
 function o:Hide() self.shown=false end
 function o:SetChecked(v) self.checked=(v==1 or v==true) end
 function o:GetChecked() return self.checked and 1 or nil end
 function o:GetName() return self.name end
 function o:SetValue(v) self.value=v; if self.scripts.OnValueChanged then self.scripts.OnValueChanged(self,v) end end
 function o:Disable() self.disabled=true end
 for _,k in ipairs({'SetPoint','SetText','SetWidth','SetHeight','SetJustifyH','SetTextColor','SetFrameStrata','SetMinMaxValues','SetValueStep'}) do o[k]=function() end end
 return o
end
function CreateFrame(kind,name,parent,template) local f=obj(name); f.kind=kind; f.parent=parent; f.template=template; frames[#frames+1]=f; if name then _G[name]=f end; return f end
UIParent={}; DEFAULT_CHAT_FRAME={AddMessage=function() end}; SlashCmdList={}
function InterfaceOptions_AddCategory(p) categories[#categories+1]=p end
function InterfaceOptionsFrame_OpenToCategory(p) opened=p end
function GetTime() return now end
function GetCVar(k) return cvars[k] end
function SetCVar(k,v) cvars[k]=v end
function PlaySoundFile(path) sounds[#sounds+1]=path end
function FlashWindow() flashes=flashes+1 end
function IsWindowFocused() return focus end
function GetBattlefieldStatus(i) return bgstatus[i] or 'none',nil,nil,nil,nil,teams[i] or 0 end
function GetNumRaidMembers() return 0 end
function GetNumPartyMembers() return 1 end
function UnitName(u) return 'Leader' end
function UnitIsPartyLeader(u) return true end
DBM={RegisterCallback=function(self,e,fn) callbacks[e]=fn end}

function UIDropDownMenu_SetWidth() end
function UIDropDownMenu_Initialize(d,fn) d.init=fn end
function UIDropDownMenu_CreateInfo() return {} end
local menu={}; function UIDropDownMenu_AddButton(info) menu[#menu+1]=info end
function UIDropDownMenu_SetSelectedValue(d,v) d.value=v end
function UIDropDownMenu_SetText(d,v) d.text=v end
for _,f in ipairs({'NyaScream.lua','Bridge.lua','Settings.lua'}) do assert(loadfile('Interface/AddOns/NyaScream/'..f))() end
local f,marker=frames[1],frames[2]
local function ev(e,...) f.scripts.OnEvent(f,e,...) end
local function tick(dt) now=now+dt; if marker.shown then marker.scripts.OnUpdate(marker,dt) end; f.scripts.OnUpdate(f,dt) end
local function packet()
 if not marker.shown then return nil end
 local colors={{1,0,0},{0,1,0},{0,0,1},{1,1,0},{1,0,1},{0,1,1}}; local d={}
 for i,c in ipairs(marker.cells) do for j,rgb in ipairs(colors) do if c.rgb[1]==rgb[1] and c.rgb[2]==rgb[2] and c.rgb[3]==rgb[3] then d[i]=j-1; break end end end
 check(d[1]==4 and d[2]==5 and d[3]==4 and d[4]==5,'header'); local a={};for i=5,20 do a[#a+1]=d[i] end
 local sum=0; for i=1,13 do sum=sum+i*a[i] end; check(sum%64==a[14]*16+a[15]*4+a[16],'checksum')
 return {seq=a[1]*64+a[2]*16+a[3]*4+a[4],event=a[5]*4+a[6],volume=a[7]*64+a[8]*16+a[9]*4+a[10],sound=a[11],flags=a[12]*4+a[13]}
end
local function expect(event,volume,sound,flags) local p=packet(); check(p and p.event==event and p.volume==volume and p.sound==sound and p.flags==flags,'payload '..event); return p end
local function done() tick(2);check(not marker.shown,'marker cleared') end
NyaScreamDB={version=4,volume=80,events={invite=false},bridge=true}; ev('ADDON_LOADED','NyaScream');ev('PLAYER_ENTERING_WORLD');local N=NyaScream;local d=N.db
check(d.version==5 and d.profiles.whisper.volume==80 and not d.events.invite,'migration'); check(#categories==2 and categories[2].parent=='NyaScream','interface');N.Reset();check(d.events.invite and d.profiles.whisper.volume==70,'reset')
local count=0;for _,v in pairs(d.events) do if v then count=count+1 end end;check(count==10,'defaults')
ev('CHAT_MSG_WHISPER'); local p1=expect(2,70,0,3);ev('READY_CHECK'); expect(2,70,0,3);tick(2);local p2=expect(3,70,0,3);check(p1.seq~=p2.seq,'distinct seq');done()
d.profiles.whisper.volume=33; d.profiles.whisper.sound=2;d.profiles.whisper.flash=false;ev('CHAT_MSG_WHISPER');expect(2,33,2,1);done()
d.profiles.ready.audio=false;ev('READY_CHECK');expect(3,70,0,2);done()
d.profiles.whisper.sound=3;ev('CHAT_MSG_WHISPER');check(not marker.shown,'muted + no flash');d.profiles.whisper.sound=1;N.SendPacket('whisper',true);expect(14,33,1,5);done()
d.backgroundOnly=false;ev('CHAT_MSG_WHISPER');expect(2,33,1,5);done();d.backgroundOnly=true
for _,e in ipairs({'CHAT_MSG_GUILD','DUEL_REQUESTED','CHAT_MSG_RAID_WARNING'}) do ev(e);check(not marker.shown,'disabled '..e) end
N.Reset();for _,e in ipairs({{'LFG_PROPOSAL_SHOW',1},{'PARTY_INVITE_REQUEST',4},{'TRADE_REQUEST',7},{'RESURRECT_REQUEST',9}}) do ev(e[1]);expect(e[2],70,0,3);done() end
bgstatus[1]='confirm';teams[1]=0;ev('UPDATE_BATTLEFIELD_STATUS');expect(5,70,0,3);done();ev('UPDATE_BATTLEFIELD_STATUS');check(not marker.shown,'BG dedup');bgstatus[2]='confirm';teams[2]=3;ev('UPDATE_BATTLEFIELD_STATUS');expect(6,70,0,3);done()
local function pull(id,secs) callbacks.DBM_TimerStart('DBM_TimerStart',id,'Pull',secs,'icon',nil,nil,0,'PullTimerCountdownDummy') end
pull('x',20);tick(9.9);check(not marker.shown,'before pull');tick(.2);expect(13,70,0,3);done();tick(2);check(not marker.shown,'pull once');callbacks.DBM_TimerStop('DBM_TimerStop','x');pull('y',20);callbacks.DBM_TimerStop('DBM_TimerStop','y');tick(15);check(not marker.shown,'pull cancel');pull('short',5);tick(.1);expect(13,70,0,3);done();ev('PLAYER_REGEN_DISABLED')
N.TestDelayed('invite');tick(4.9);check(not marker.shown,'delayed test pending');tick(.2);expect(4,70,0,3);done()
NyaScreamSlidervolume:SetValue(41);check(d.profiles.whisper.volume==41,'UI volume');menu={};NyaScreamDropevent.init();menu[3].func();check(NyaScreamSlidervolume.value==70,'independent selection');NyaScreamSlidervolume:SetValue(85);check(d.profiles.ready.volume==85 and d.profiles.whisper.volume==41,'independent volume');menu={};NyaScreamDropsound.init();menu[2].func();check(d.profiles.ready.sound==1,'sound select');ev('READY_CHECK');expect(3,85,1,3);done()
ev('CHAT_MSG_WHISPER');N.ClearPackets();check(not marker.shown,'clear packets');d.enabled=false;ev('READY_CHECK');check(not marker.shown,'global disable');check(#sounds==0 and next(cvars)==nil,'no game sound or CVar writes');check(flashes>0,'native attention invoked')
N.Reset();local saved=FlashWindow;local before=flashes
N.SendPacket('whisper',true);expect(14,70,0,5);check(flashes==before,'preview no flash');done()
d.profiles.whisper.flash=false;N.Notify('whisper');expect(2,70,0,1);check(flashes==before,'disabled flash');done()
d.profiles.whisper.flash=true;focus=true;N.Notify('whisper');expect(2,70,0,3);check(flashes==before,'known foreground no native flash');done()
focus=false;N.Notify('whisper');expect(2,70,0,3);check(flashes==before+1,'background native flash');done()
local savedFocus=IsWindowFocused;IsWindowFocused=nil;N.Notify('whisper');expect(2,70,0,3);check(flashes==before+2,'unknown focus native flash');done()
FlashWindow=nil;N.Notify('whisper');expect(2,70,0,3);check(flashes==before+2,'ordinary client packet intact');done()
FlashWindow=function() error('unavailable') end;N.Notify('whisper');expect(2,70,0,3);done()
FlashWindow=saved;IsWindowFocused=savedFocus
N.Notify('whisper');local count=flashes;N.Notify('ready');check(flashes==count,'queued request not premature');tick(2);check(flashes==count+1,'queued request once');done()
check(#sounds==0 and next(cvars)==nil,'no game audio or CVar changes after native fallback')
print('PASS: '..assertions..' assertions ('.._VERSION..', mock WoW API)')
