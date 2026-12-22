//go:build windows

package ownerperm

import "syscall"

// The advapi32 calls, which doc.go's go:generate line turns into
// zsyscall_windows.go. The handle-based calls read and write a descriptor
// through the handle the checks were made on (0103-MADR D3).

//sys	convertStringSecurityDescriptorToSecurityDescriptor(sddl string, revision uint32, sd **securityDescriptor, size *uint32) (err error) = advapi32.ConvertStringSecurityDescriptorToSecurityDescriptorW
//sys	getSecurityDescriptorDacl(sd *securityDescriptor, present *int32, dacl **acl, defaulted *int32) (err error) = advapi32.GetSecurityDescriptorDacl
//sys	getSecurityDescriptorControl(sd *securityDescriptor, control *uint16, revision *uint32) (err error) = advapi32.GetSecurityDescriptorControl
//sys	getSecurityInfo(handle syscall.Handle, objectType uint32, info uint32, owner **syscall.SID, group **syscall.SID, dacl **acl, sacl **acl, sd **securityDescriptor) (ret error) = advapi32.GetSecurityInfo
//sys	setSecurityInfo(handle syscall.Handle, objectType uint32, info uint32, owner *syscall.SID, group *syscall.SID, dacl *acl, sacl *acl) (ret error) = advapi32.SetSecurityInfo
//sys	getAce(a *acl, index uint32, ace **aceHeader) (err error) = advapi32.GetAce

// securityDescriptor is a SECURITY_DESCRIPTOR, only ever behind a pointer
// the system allocated.
type securityDescriptor struct{}

// acl is an ACL's header (winnt.h).
type acl struct {
	revision byte
	sbz1     byte
	size     uint16
	aceCount uint16
	sbz2     uint16
}

// aceHeader is an ACE_HEADER (winnt.h). An ACCESS_ALLOWED_ACE follows it
// with its mask, then the SID.
type aceHeader struct {
	aceType  byte
	aceFlags byte
	aceSize  uint16
}

// Values from the Windows SDK: sddl.h, accctrl.h, winnt.h and fileapi.h.
const (
	sddlRevision1                    = 1
	seFileObject                     = 1
	ownerSecurityInformation         = 0x00000001
	daclSecurityInformation          = 0x00000004
	protectedDACLSecurityInformation = 0x80000000
	seDACLProtected                  = 0x1000
	accessAllowedACEType             = 0
	objectInheritACE                 = 0x1
	containerInheritACE              = 0x2
	fileAllAccess                    = 0x001f01ff
	readControl                      = 0x00020000
	writeDAC                         = 0x00040000
	writeOwner                       = 0x00080000
	fileReadAttributes               = 0x00000080
	fileFlagOpenReparsePoint         = 0x00200000
	shareAll                         = syscall.FILE_SHARE_READ | syscall.FILE_SHARE_WRITE | syscall.FILE_SHARE_DELETE
)

// Well-known SIDs.
const (
	sidAdministrators = "S-1-5-32-544"
	sidSystem         = "S-1-5-18"
)
