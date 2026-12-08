import test from 'node:test'
import assert from 'node:assert/strict'
import {diskState} from '../web/src/probe-disk.ts'

test('a probe that proves the disk path is unusable reports the path and reason',()=>{
 const state=diskState({disk_path:'/var/lib/nekopass',metrics:{disk_ready:false,disk_error:'statfs /var/lib/nekopass: no such file or directory'}})
 assert.equal(state.state,'error')
 assert.match(state.message,/磁盘路径不可用/)
 assert.match(state.message,/\/var\/lib\/nekopass/)
 assert.match(state.message,/no such file or directory/)
})

test('a node without samples still shows the waiting state',()=>{
 assert.deepEqual(diskState({disk_path:'/',metrics:null}),{state:'waiting'})
})

test('an older agent that reports no disk_error still explains the failure',()=>{
 const withPath=diskState({disk_path:'/srv/data',metrics:{disk_ready:false}})
 assert.equal(withPath.state,'error')
 assert.match(withPath.message,/\/srv\/data/)
 const withoutDetails=diskState({metrics:{disk_ready:false}})
 assert.deepEqual(withoutDetails,{state:'error',message:'磁盘采样不可用'})
})

test('a healthy disk sample keeps the chart state',()=>{
 assert.deepEqual(diskState({disk_path:'/',metrics:{disk_ready:true,disk_used:100,disk_total:200}}),{state:'ready'})
})
