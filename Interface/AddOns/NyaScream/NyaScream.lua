-- Notifications for WotLK 3.3.5a: Windows shell bridge or standalone Lua fallback.
local N = {}; NyaScream = N
N.root = "Interface\\AddOns\\NyaScream\\Sounds\\"
N.events = {
 {"dungeon","Найдено подземелье",true}, {"whisper","Личное сообщение",true},
 {"ready","Проверка готовности",true}, {"invite","Приглашение в группу / рейд",true},
 {"bg","Найдено поле боя",true}, {"arena","Найдена арена",true},
 {"trade","Запрос на обмен",true}, {"disconnect","Отключение от сервера (недоступно)",true},
 {"resurrect","Воскрешение",true}, {"duel","Приглашение на дуэль",false},
 {"warning","Рейдовое предупреждение",false}, {"guild","Сообщение в гильдии",false},
 {"pull","DBM: предупреждение перед пулом",true},
}
local eventMap = {LFG_PROPOSAL_SHOW="dungeon", CHAT_MSG_WHISPER="whisper", READY_CHECK="ready", PARTY_INVITE_REQUEST="invite", TRADE_REQUEST="trade", RESURRECT_REQUEST="resurrect", DUEL_REQUESTED="duel", CHAT_MSG_RAID_WARNING="warning", CHAT_MSG_GUILD="guild"}
local f=CreateFrame("Frame"); local db, pull, testAt, callbacks, callbackDBM
local bg, last, unavailable = {}, {}, {}
local labels={}; for _,e in ipairs(N.events) do labels[e[1]]=e[2] end
function N.Say(s) if DEFAULT_CHAT_FRAME then DEFAULT_CHAT_FRAME:AddMessage("|cff80cfffNyaScream:|r "..s) end end
local function bool(v,d) if type(v)=="boolean" then return v end return d end
local function bounded(v,d,a,b,step) v=tonumber(v) or d; if v~=v then v=d end; return math.max(a,math.min(b,math.floor(v/step+.5)*step)) end
function N.Defaults()
 local t={version=5,profiles={},bridge=true,enabled=true,sound=true,flash=true,backgroundOnly=true,unknownSound=false,volume=70,lead=10,custom=false,events={}}
 for _,e in ipairs(N.events) do t.events[e[1]]=e[3]; t.profiles[e[1]]={volume=70,sound=0,audio=true,flash=true} end; return t
end
local function init()
 local old=type(NyaScreamDB)=="table" and NyaScreamDB or {}
 if old.version~=3 and old.version~=4 and old.version~=5 then old=N.Defaults() end
 old.version=5 -- never change game sound settings automatically
 local d=N.Defaults(); for _,k in ipairs({"bridge","enabled","sound","flash","backgroundOnly","unknownSound","custom"}) do old[k]=bool(old[k],d[k]) end
 old.volume=bounded(old.volume,70,0,100,10); old.lead=bounded(old.lead,10,1,60,1)
 if type(old.events)~="table" then old.events={} end
 for _,e in ipairs(N.events) do old.events[e[1]]=bool(old.events[e[1]],e[3]) end
 if type(old.profiles)~="table" then old.profiles={} end
 for _,e in ipairs(N.events) do
  local k=e[1]; local pr=type(old.profiles[k])=="table" and old.profiles[k] or {}
  pr.volume=bounded(pr.volume,old.volume,0,100,1); pr.sound=bounded(pr.sound,old.custom and 2 or 0,0,3,1)
  pr.audio=bool(pr.audio,old.sound); pr.flash=bool(pr.flash,old.flash); old.profiles[k]=pr
 end
 old.bridge=true; db=old; NyaScreamDB=db; N.db=db
end
function N.Native()
 if type(_G.NyaNativeVersion)~="function" or type(_G.NyaIsWindowFocused)~="function" or type(_G.NyaPlaySound)~="function" or type(_G.NyaFlashWindow)~="function" then return false end
 local ok,v=pcall(_G.NyaNativeVersion); return ok and v==1
end
function N.Focus()
 if N.Native() then
  local ok,v=pcall(_G.NyaIsWindowFocused)
  if ok and type(v)=="boolean" then return v end
  return nil -- native unknown is distinct from background
 end
 if type(_G.IsWindowFocused)=="function" then
  local ok,v=pcall(_G.IsWindowFocused)
  if ok then if v==true or v==1 then return true elseif v==false or v==0 or v==nil then return false end end
 end
 return nil
end
local function flashFunction()
 if N.Native() then return _G.NyaFlashWindow end
 if type(_G.FlashWindow)=="function" then return _G.FlashWindow end
 if type(_G.FlashClientIcon)=="function" then return _G.FlashClientIcon end
 if type(_G.flashwindow)=="function" then return _G.flashwindow end
end
function N.Status()
 if db and db.bridge then return "Windows-мост (цветовой канал) | DBM: "..(callbacks and "callbacks" or "сообщения") end
 local focus=N.Focus(); return (N.Native() and "Native 1 | " or "Lua | ").."Подсветка: "..(flashFunction() and "доступна" or "нет API").." | Фокус: "..(focus==nil and "нет API" or (focus and "активно" or "в фоне")).." | DBM: "..(callbacks and "callbacks" or "сообщения")
end
function N.BackgroundSound(v)
 if v~=nil then pcall(SetCVar,"Sound_EnableSoundWhenGameIsInBG",v and "1" or "0") end
 return GetCVar("Sound_EnableSoundWhenGameIsInBG")=="1"
end
function N.Play()
 if not db or not db.sound or db.volume==0 then return end
 if N.Native() then
  local ok,v=pcall(_G.NyaPlaySound,db.volume,db.custom)
  if not ok or v~=true then return false end
  return true
 end
 local path=N.root..(db.custom and "Custom.ogg" or ("Nya_"..db.volume..".ogg"))
 return pcall(PlaySoundFile,path)
end
function N.Notify(kind, test)
 if not db or not labels[kind] or (not test and (not db.enabled or not db.events[kind] or kind=="disconnect")) then return end
 if db.bridge then
  local now=GetTime(); if not test and last[kind] and now-last[kind]<.25 then return end
  last[kind]=now
  if N.SendPacket then N.SendPacket(kind, false) end
  return
 end
 local focus=N.Focus()
 if not test and db.backgroundOnly and focus==true then return end
 -- Unknown focus: never pretend to know. Native flash can be requested; sound requires explicit opt-in.
 local now=GetTime(); if not test and last[kind] and now-last[kind]<.25 then return end
 last[kind]=now
 local flash=flashFunction(); if db.flash and flash then pcall(flash) end
 if test or not db.backgroundOnly or focus==false or db.unknownSound then N.Play() end
end
local testKind="whisper"
function N.TestDelayed(kind) testKind=labels[kind] and kind or "whisper"; testAt=GetTime()+5; N.Say("Тест через 5 секунд: переключитесь в другое окно.") end
function N.Reset() if not db then return end; local d=N.Defaults(); for k,v in pairs(d) do db[k]=v end; pull=nil; last={}; if N.ClearPackets then N.ClearPackets() end; if N.Refresh then N.Refresh() end end
local function checkPvp(notify)
 if type(GetBattlefieldStatus)~="function" then return end
 for i=1,MAX_BATTLEFIELD_QUEUES or 3 do
  local status,_,_,_,_,team=GetBattlefieldStatus(i)
  if notify and status=="confirm" and bg[i]~="confirm" then N.Notify((tonumber(team) or 0)>0 and "arena" or "bg") end
  bg[i]=status
 end
end
local function startPull(seconds,id)
 seconds=tonumber(seconds); if not seconds or seconds~=seconds or seconds<0 or seconds>60 then return end
 if seconds==0 then pull=nil; return end
 if not db or not db.enabled or not db.events.pull then pull=nil; return end
 pull={ends=GetTime()+seconds,id=id,fired=false}
end
local function dbmStart(_,id,_,duration,_,kind,_,_,mod)
 if mod=="PullTimerCountdownDummy" or kind=="pull" then startPull(duration,id) end
end
local function dbmStop(_,id) if pull and pull.id==id then pull=nil end end
local function dbmUpdate(_,id,elapsed,total)
 if pull and pull.id==id and tonumber(elapsed) and tonumber(total) then pull.ends=GetTime()+math.max(0,total-elapsed) end
end
local function connectDBM()
 if type(DBM)~="table" or type(DBM.RegisterCallback)~="function" or callbackDBM==DBM then return end
 callbackDBM=DBM
 local ok=pcall(DBM.RegisterCallback,DBM,"DBM_TimerStart",dbmStart)
 local ok2=pcall(DBM.RegisterCallback,DBM,"DBM_TimerStop",dbmStop)
 if ok and ok2 then callbacks=true; pcall(DBM.RegisterCallback,DBM,"DBM_TimerUpdate",dbmUpdate) end
end
local function authorized(sender)
 if type(sender)~="string" then return false end
 if type(DBM)=="table" and type(DBM.GetRaidRank)=="function" then local ok,rank=pcall(DBM.GetRaidRank,DBM,sender); if ok and type(rank)=="number" then return rank>0 end end
 local name=sender:match("^[^-]+")
 for i=1,GetNumRaidMembers() do local n,rank=GetRaidRosterInfo(i); if n==name then return (rank or 0)>0 end end
 for i=1,GetNumPartyMembers() do local unit="party"..i; if UnitName(unit)==name and UnitIsPartyLeader(unit) then return true end end
 return false
end
local function onMessage(prefix,msg,channel,sender)
 if callbacks then return end -- one source only; DBM callback is authoritative when available
 if channel~="PARTY" and channel~="RAID" then return end
 if not authorized(sender) or type(msg)~="string" then return end
 local seconds
 if prefix=="DBMv4-PT" then seconds=msg:match("^(%d+)$") or msg:match("^(%d+)\t")
 elseif prefix=="DBM" or prefix=="D4" or prefix=="DBMv4" then seconds=msg:match("^PT\t(%d+)$") or msg:match("^PT\t(%d+)\t") end
 if seconds then startPull(seconds,"network") end
end
local function register(e) local ok=pcall(f.RegisterEvent,f,e); if not ok then unavailable[e]=true end end
for e in pairs(eventMap) do register(e) end
for _,e in ipairs({"ADDON_LOADED","PLAYER_ENTERING_WORLD","PLAYER_LEAVING_WORLD","PLAYER_REGEN_DISABLED","UPDATE_BATTLEFIELD_STATUS","CHAT_MSG_ADDON"}) do register(e) end
f:SetScript("OnEvent",function(_,event,...)
 if event=="ADDON_LOADED" then
  local addon=...; if addon=="NyaScream" then init(); connectDBM(); if N.MakeSettings then N.MakeSettings() end; if not db.bridge and not N.Native() and not N.BackgroundSound() then N.Say("Для звука в фоне включите соответствующую настройку в меню NyaScream.") end; if not db.bridge and N.Focus()==nil then N.Say("API фокуса не найден. Подсветка доступна при наличии FlashWindow; звук в неизвестном фокусе можно разрешить в настройках.") end
  elseif addon=="DBM-Core" and db then connectDBM() end; return
 end
 if not db then return end
 if event=="PLAYER_ENTERING_WORLD" then pull=nil; checkPvp(false); connectDBM(); return end
 if event=="PLAYER_LEAVING_WORLD" or event=="PLAYER_REGEN_DISABLED" then pull=nil; if event=="PLAYER_LEAVING_WORLD" and N.ClearPackets then N.ClearPackets() end; return end
 if event=="UPDATE_BATTLEFIELD_STATUS" then checkPvp(true); return end
 if event=="CHAT_MSG_ADDON" then onMessage(...); return end
 if eventMap[event] then N.Notify(eventMap[event]) end
end)
f:SetScript("OnUpdate",function()
 if not db or (not pull and not testAt) then return end
 local now=GetTime()
 if testAt and now>=testAt then testAt=nil; N.Notify(testKind,true) end
 if pull then
  if not db.enabled or not db.events.pull or now>=pull.ends then pull=nil
  elseif not pull.fired and pull.ends-now<=db.lead then pull.fired=true; N.Notify("pull") end
 end
end)
SLASH_NYASCREAM1="/fn"; SLASH_NYASCREAM2="/nyascream"
SlashCmdList.NYASCREAM=function(msg)
 if not db then return end
 local cmd,arg=(msg or ""):lower():match("^%s*(%S*)%s*(%S*)")
 if cmd=="" or cmd=="settings" then if N.panel then InterfaceOptionsFrame_OpenToCategory(N.panel); InterfaceOptionsFrame_OpenToCategory(N.panel) end
 elseif cmd=="status" then N.Say(N.Status()); N.Say("Звук WoW в фоне (не требуется в режиме моста): "..tostring(N.BackgroundSound())); for _,e in ipairs(N.events) do N.Say(e[1]..": "..tostring(db.events[e[1]])) end; for e in pairs(unavailable) do N.Say("Недоступное событие: "..e) end
 elseif cmd=="test" and arg=="delay" then N.TestDelayed()
 elseif cmd=="test" and labels[arg] and arg~="disconnect" then N.Notify(arg,true)
 elseif cmd=="on" or cmd=="off" then db.enabled=cmd=="on"; if not db.enabled then pull=nil; if N.ClearPackets then N.ClearPackets() end end
 elseif cmd=="toggle" and labels[arg] then db.events[arg]=not db.events[arg]
 elseif cmd=="background" and (arg=="on" or arg=="off") then N.BackgroundSound(arg=="on")
 else N.Say("/fn settings | status | test delay | test EVENT | toggle EVENT | on | off") end
 if N.Refresh then N.Refresh() end
end
