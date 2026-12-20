'use strict';
// Isolated browser test payloads shaped like the existing authenticated APIs.
// This file is never imported by production UI code or Go-embedded assets.
module.exports={
  state:{
    local_device:{id:'fixture-pc',name:'Fixture Windows Host',ip:'192.0.2.10',avatar_emoji:'PC'},
    peers:[
      {id:'fixture-peer-a',name:'Fixture Phone Alpha',ip:'192.0.2.11',port:43889,is_online:true,platform:'android',avatar_emoji:'A'},
      {id:'fixture-peer-b',name:'Fixture Laptop Beta',ip:'192.0.2.12',port:43889,is_online:false,platform:'windows',avatar_emoji:'B'}
    ],
    lan_devices:[{ip:'192.0.2.30',hostname:'Fixture Router',device_type:'router',is_nearmitra:false},{ip:'192.0.2.31',hostname:'Fixture Printer',device_type:'printer',is_nearmitra:false}],
    router:{ssid:'Fixture LAN',ip:'192.0.2.10',speed:'Fixture metadata',interface:'Fixture Ethernet'},
    logs:['[19:40:00] [CHAT] PRIVATE_FIXTURE_PAYLOAD','[19:40:01] [NEARBY] Fixture connection observation'],
    transfers:[],typing_peers:[],settings:{autostart:false,notifications:false,theme:'dark',save_dir:'PRIVATE_FIXTURE_PATH'},
    cctv:{active:false,is_recording:false,selected_filter:'none',torch_on:false},voice:{active:false,ringing:false,is_video:false},
    ai:{provider:'none',model:'',last_query:'',last_response:'',is_busy:false},
    chat_revision:'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',
    chat_page:{version:1,status:'page',revision:'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa',offset:0,next_offset:0,total:0,rows:[]}
  },
  workspace:{workspace:{version:1,available:true,observed_at:'2026-12-15T12:00:00Z',
    battery:{operation_id:'phone.battery.snapshot',last_success:{percent:57,charging:false,observed_at:'2026-12-15T12:00:00Z'},latest_attempt:{status:'success'},stale:true},
    scale:{operation_id:'gateway.scale.read_weight',last_success:{weight_kg:0,received_at:'2026-12-15T12:00:00Z'},latest_attempt:{status:'success'},stale:true},
    extension_capabilities:[{name:'Fixture retained temperature',operation_id:'sensor.read',extension_id:'fixture-simulator',unit:'degC',value_type:'number',simulated:true,readiness:'available',stale:true,
      last_observation:{extension_id:'fixture-simulator',operation_id:'sensor.read',unit:'degC',value_type:'number',value:17.125,simulated:true,observed_at:'2026-12-15T12:00:00Z',source_id:'fixture-temperature'}}]},
    peers:[]},
  extensions:{version:1,extension:{manifest:{id:'nearmitra.sample-device-simulator',name:'Fixture bundled simulator'},installed:true,enabled:false}},
  wan:{enabled:false,mode:'off',device_id:'fixture-wan-local',trusted_devices:[{id:'fixture-wan-peer',name:'Fixture WAN Device',platform:'windows',is_online:false}],pending_requests:[],active_sessions:[]},
  hardware:{hardware:{last_scanned:'2026-12-15T12:00:00Z',scan_error:'',wifi_online:false,wifi_adapter:'',is_scanning:false,wifi_direct:false,
    bluetooth_ble:true,bluetooth_radio:'Fixture Bluetooth Radio',lan_online:true,lan_adapter:'Fixture Ethernet',nfc_supported:true,nfc_active:true,nfc_reader_name:'Fixture NFC Reader',
    has_builtin_speaker:true,has_builtin_mic:true,has_builtin_cam:true,
    usb_devices:[{id:'fixture-usb-1',name:'Fixture USB Camera',category:'usb',port_or_bus:'Fixture USB bus',status:'OK',is_virtual:false,description:'Fixture hardware metadata'}],
    audio_devices:[],camera_devices:[],scanner_devices:[],nfc_devices:[{id:'fixture-nfc-1',name:'Fixture NFC Reader',category:'nfc',status:'OK'}],serial_com_ports:[]},devices:[]},
  nfc:{tag_id:'FIXTURE-NFC-001',ndef_data:'Fixture NFC payload'},
  pairing:{success:true},scan:{scanning:true}
};
