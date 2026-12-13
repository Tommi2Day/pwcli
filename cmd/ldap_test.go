package cmd

import (
	"fmt"
	"os"
	"testing"

	"github.com/go-ldap/ldap/v3"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tommi2day/gomodules/common"
	"github.com/tommi2day/gomodules/ldaplib"
	"github.com/tommi2day/pwcli/test"
)

const LdapBaseDn = "dc=example,dc=local"
const LdapAdminUser = "cn=admin," + LdapBaseDn
const LdapAdminPassword = "admin"
const LdapConfigUser = "cn=config"
const LdapConfigPassword = configKey
const LdapTestUserDN = "cn=test,ou=Users," + LdapBaseDn
const LdapTestUserPassword = testID
const LdapTestUser2DN = "cn=test2,ou=Users," + LdapBaseDn
const LdapTestUser2Password = "test2"
const LdapNewPassword = "newpassword"

func TestGetNewLapPassword(t *testing.T) {
	tests := []struct {
		name         string
		flagPassword string
		envPassword  string
		want         string
	}{
		{
			name:         "flag takes precedence over environment",
			flagPassword: "flag-password",
			envPassword:  "env-password",
			want:         "flag-password",
		},
		{
			name:        "environment is used when flag is empty",
			envPassword: "env-password",
			want:        "env-password",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("LDAP_NEW_PASSWORD", tt.envPassword)
			cmd := &cobra.Command{}
			cmd.Flags().String("new-password", tt.flagPassword, "")
			cmd.Flags().Bool("generate", false, "")

			got, err := getNewLapPassword(cmd)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

var sshkey = `ssh-rsa AAAAB3NzaC1yc2EAABBDAQABAFFBAQDX9uIBEySOR6tASa4RIgUo6TTOi+o3hIWkxJGlfajHQY9f73LONotAPKgDfEdvrvY+0
pW3zXe3pmr4GhQzP2c1EMYmwVdkkQLtn/FHFICLHCyihN2byMe14v4iv1em6XXLqVB7cbxi2XKHHfa50tqgeEJTIRVbFVht9WCdHQ9VUvwnCUda6wDt3E1q+
tAaUOldrfFl3KR4LQThOUOEOtaG1eU2Q/fk1j5qLMH2sDtzYnTp2MgLVAElC7XH9QDWz4+I3uxeYOweUhvBnBx+Ti2ZkzZjchRbkawa4v/woySmWove7nzp
BPYWJ8mBdRecVfcY+/jZDSe2Phgfzgf3cRTvs3tF test@ldap`
var sshkey2 = `ssh-rsa AAAAB3NzaC1yc2EAABBDAQABAFFBAQDX9uIBEySOR6tASa4RIgUo6TTOi+o3hIWkxJGlfajHQY9f73LONotAPKgDfEdvrvY+0
pW3zXe3pmr4GhQzP2c1EMYmwVdkkQLtn/FHFICLHCyihN2byMe14v4iv1em6XXLqVB7cbxi2XKHHfa50tqgeEJTIRVbFVht9WCdHQ9VUvwnCUda6wDt3E1q+
tAaUOldrfFl3KR4LQThOUOEOtaG1eU2Q/fk1j5qLMH2sDtzYnTp2MgLVAElC7XH9QDWz4+I3uxeYOweUhvBnBx+Ti2ZkzZjchRbkawa4v/woySmWove7nzp
BPYWJ8mBdRecVfcY+/jZDSe2Phgfzgf3cRTvs3tF test2@ldap`
var lc *ldaplib.LdapConfigType

func TestLdap(t *testing.T) {
	var err error
	var server string
	var sslport int
	var out string

	test.InitTestDirs()
	err = os.Chdir(test.TestDir)
	require.NoErrorf(t, err, "ChDir failed")
	ldapAdmin := test.TestData
	sshkeyfile := ldapAdmin + "/id_rsa.pub"
	sshkeyfile2 := ldapAdmin + "/id_rsa2.pub"
	//nolint gosec
	err = common.WriteStringToFile(sshkeyfile, sshkey)
	require.NoErrorf(t, err, "Create test id_rsa.pub failed")
	//nolint gosec
	err = common.WriteStringToFile(sshkeyfile2, sshkey2)
	require.NoErrorf(t, err, "Create test id_rsa2.pub failed")

	// isolate from the caller's environment, otherwise the "without bind pass" tests
	// bind with LDAP_BIND_PASSWORD instead of the password written to the prompt
	t.Setenv("LDAP_BIND_DN", "")
	t.Setenv("LDAP_BIND_PASSWORD", "")

	// redirect Stdin for test
	r, w, err := os.Pipe()
	require.NoErrorf(t, err, "Pipe failed")
	inputReader = r

	// prepare or skip container based tests
	if os.Getenv("SKIP_LDAP") != "" {
		t.Skip("Skipping LDAP testing in CI environment")
	}
	ldapContainer, err = prepareLdapContainer()
	defer common.DestroyDockerContainer(ldapContainer)
	require.NoErrorf(t, err, "Ldap Server not available:%s", err)
	require.NotNil(t, ldapContainer, "Prepare failed")
	if err != nil || ldapContainer == nil {
		t.Fatal("LDAP server not available")
	}

	server, sslport = common.GetContainerHostAndPort(ldapContainer, "636/tcp")

	base := LdapBaseDn
	lc = ldaplib.NewConfig(server, sslport, true, true, base, ldapTimeout)

	t.Run("Ldap Connect", func(t *testing.T) {
		t.Logf("Connect '%s' using SSL on port %d", LdapAdminUser, sslport)
		err = lc.Connect(LdapAdminUser, LdapAdminPassword)
		require.NoErrorf(t, err, "admin Connect returned error %v", err)
		assert.NotNilf(t, lc.Conn, "Ldap Connect is nil")
		assert.IsType(t, &ldap.Conn{}, lc.Conn, "returned object ist not ldap connection")
		if lc.Conn == nil {
			t.Fatalf("No valid Connection, terminate")
			return
		}
	})
	t.Run("change NonAdmin ssh key", func(t *testing.T) {
		args := []string{
			cmdLdap,
			ldapAliasChangeSSH,
			flagLdapHost, server,
			flagLdapPort, fmt.Sprintf("%d", sslport),
			flagLdapTLS, boolTrue,
			flagLdapInsecure, boolTrue,
			flagLdapBase, LdapBaseDn,
			flagLdapBindDN, LdapTestUserDN,
			flagLdapBindPass, LdapTestUserPassword,
			"--sshpubkeyfile", sshkeyfile,
			flagInfo,
			flagUnitTest,
		}
		out, err = common.CmdRun(RootCmd, args)
		require.NoErrorf(t, err, "Command returned error: %s", err)
		t.Log(out)
		assert.Containsf(t, out, "SUCCESS: ", "Output not as expected")
		_ = ldapPassCmd.Flags().Set("new_password", "")
	})
	t.Run("set SSH Key by Admin", func(t *testing.T) {
		args := []string{
			cmdLdap,
			ldapAliasChangeSSH,
			flagLdapHost, server,
			flagLdapPort, fmt.Sprintf("%d", sslport),
			flagLdapTLS, boolTrue,
			flagLdapInsecure, boolTrue,
			flagLdapBase, LdapBaseDn,
			flagLdapBindDN, LdapAdminUser,
			flagLdapBindPass, LdapAdminPassword,
			flagLdapTargetDN, LdapTestUserDN,
			"--sshpubkeyfile", sshkeyfile,
			flagInfo,
			flagUnitTest,
		}
		out, err = common.CmdRun(RootCmd, args)
		require.NoErrorf(t, err, "Command returned error: %s", err)
		t.Log(out)
		assert.Containsf(t, out, "SUCCESS: ", "Output not as expected")
		_ = ldapSSHCmd.Flags().Set("ldap.targetdn", "")
	})
	t.Run("set SSH Key without class", func(t *testing.T) {
		args := []string{
			cmdLdap,
			ldapAliasChangeSSH,
			flagLdapHost, server,
			flagLdapPort, fmt.Sprintf("%d", sslport),
			flagLdapTLS, boolTrue,
			flagLdapInsecure, boolTrue,
			flagLdapBase, LdapBaseDn,
			flagLdapBindDN, LdapTestUser2DN,
			flagLdapBindPass, LdapTestUser2Password,
			"--sshpubkeyfile", sshkeyfile,
			flagInfo,
			flagUnitTest,
		}
		out, err = common.CmdRun(RootCmd, args)
		require.Errorf(t, err, "Command should return error")
		t.Log(out)
		assert.ErrorContainsf(t, err, "objectclass ldapPublicKey not found", "Error not as expected")
		_ = ldapPassCmd.Flags().Set("ldap.targetdn", "")
	})
	t.Run("change NonAdmin Ldap password", func(t *testing.T) {
		args := []string{
			cmdLdap,
			ldapAliasChangePass,
			flagLdapHost, server,
			flagLdapPort, fmt.Sprintf("%d", sslport),
			flagLdapTLS, boolTrue,
			flagLdapInsecure, boolTrue,
			flagLdapBase, LdapBaseDn,
			flagLdapBindDN, LdapTestUserDN,
			flagLdapBindPass, LdapTestUserPassword,
			"--new-password", LdapNewPassword,
			flagLdapTargetDN, "",
			flagInfo,
			flagUnitTest,
		}
		out, err = common.CmdRun(RootCmd, args)
		require.NoErrorf(t, err, "Command returned error: %s", err)
		t.Log(out)
		assert.Containsf(t, out, "SUCCESS: ", "Output not as expected")
		_ = ldapPassCmd.Flags().Set("new-password", "")
		_ = ldapPassCmd.Flags().Set("ldap.targetdn", "")
	})
	t.Run("change Ldap password by Admin", func(t *testing.T) {
		args := []string{
			cmdLdap,
			ldapAliasChangePass,
			flagLdapHost, server,
			flagLdapPort, fmt.Sprintf("%d", sslport),
			flagLdapTLS, boolTrue,
			flagLdapInsecure, boolTrue,
			flagLdapBase, LdapBaseDn,
			flagLdapBindDN, LdapAdminUser,
			flagLdapBindPass, LdapAdminPassword,
			flagLdapTargetDN, LdapTestUser2DN,
			"--new-password", LdapNewPassword,
			flagProfileset, ldapPasswordProfile,
			flagInfo,
			flagUnitTest,
		}
		out, err = common.CmdRun(RootCmd, args)
		require.NoErrorf(t, err, "Command returned error: %s", err)
		t.Log(out)
		assert.Containsf(t, out, "SUCCESS: ", "Output not as expected")
		_ = ldapPassCmd.Flags().Set("new-password", "")
		_ = ldapPassCmd.Flags().Set("ldap.targetdn", "")
	})
	t.Run("change Ldap password by Admin with prompt", func(t *testing.T) {
		args := []string{
			cmdLdap,
			ldapAliasChangePass,
			flagLdapHost, server,
			flagLdapPort, fmt.Sprintf("%d", sslport),
			flagLdapTLS, boolTrue,
			flagLdapInsecure, boolTrue,
			flagLdapBase, LdapBaseDn,
			flagLdapBindDN, LdapAdminUser,
			flagLdapBindPass, LdapAdminPassword,
			flagLdapTargetDN, LdapTestUser2DN,
			flagInfo,
			flagUnitTest,
		}
		// with --unit-test the new password is prompted only once (no repeat prompt),
		// so write exactly one line; a leftover line would be read by the next prompt
		_, _ = fmt.Fprintf(w, "%s\n", LdapNewPassword+"1")
		out, err = common.CmdRun(RootCmd, args)
		require.NoErrorf(t, err, "Command returned error: %s", err)
		t.Log(out)
		assert.Containsf(t, out, "SUCCESS: ", "Output not as expected")
		_ = ldapPassCmd.Flags().Set("new-password", "")
		_ = ldapPassCmd.Flags().Set("ldap.targetdn", "")
	})
	t.Run("change and generate password", func(t *testing.T) {
		np := ldapPassCmd.Flags().Lookup("new-password")
		np.Changed = false
		args := []string{
			cmdLdap,
			ldapAliasChangePass,
			flagLdapHost, server,
			flagLdapPort, fmt.Sprintf("%d", sslport),
			flagLdapTLS, boolTrue,
			flagLdapInsecure, boolTrue,
			flagLdapBase, LdapBaseDn,
			flagLdapBindDN, LdapAdminUser,
			flagLdapBindPass, LdapAdminPassword,
			flagLdapTargetDN, LdapTestUser2DN,
			"--generate",
			flagInfo,
			flagUnitTest,
		}
		out, err = common.CmdRun(RootCmd, args)
		require.NoErrorf(t, err, "Command returned error: %s", err)
		t.Log(out)
		assert.Containsf(t, out, "SUCCESS: ", "Output not as expected")
		assert.Containsf(t, out, "generated Password: ", "Output not as expected")
		_ = ldapPassCmd.Flags().Set("ldap.targetdn", "")
		targetDN = ""
	})
	_ = os.Setenv("LDAP_BASE_DN", LdapBaseDn)
	viper.Set("ldap.base", "")
	t.Run("Show Attributes without basedn", func(t *testing.T) {
		ldapBaseDN = ""
		args := []string{
			cmdLdap,
			"show",
			flagLdapHost, server,
			flagLdapPort, fmt.Sprintf("%d", sslport),
			flagLdapTLS, boolTrue,
			flagLdapInsecure, boolTrue,
			flagLdapBindDN, LdapAdminUser,
			flagLdapBindPass, LdapAdminPassword,
			"--ldap.targetuser", "test2",
			flagDebug,
			flagUnitTest,
		}
		out, err = common.CmdRun(RootCmd, args)
		require.NoErrorf(t, err, "Command returned error: %s", err)
		t.Log(out)
		assert.Containsf(t, out, "sn: test2", "Output not as expected")
	})
	t.Run("Show groups without bind pass", func(t *testing.T) {
		ldapBaseDN = ""
		ldapBindPassword = ""
		args := []string{
			cmdLdap,
			"groups",
			flagLdapHost, server,
			flagLdapPort, fmt.Sprintf("%d", sslport),
			flagLdapTLS, boolTrue,
			flagLdapInsecure, boolTrue,
			flagLdapBindDN, LdapAdminUser,
			// flagLdapBindPass, LdapAdminPassword,
			"--ldap.targetuser", "test2",
			flagInfo,
			flagUnitTest,
		}

		// write to Stdin
		_, _ = fmt.Fprintf(w, "%s\n", LdapAdminPassword)
		out, err = common.CmdRun(RootCmd, args)
		require.NoErrorf(t, err, "Command returned error: %s", err)
		t.Log(out)
		assert.Containsf(t, out, "Group: cn=ssh,ou=Groups,dc=example,dc=local", "Output not as expected")
	})
	t.Run("Show group members without bind pass", func(t *testing.T) {
		ldapBaseDN = ""
		ldapBindPassword = ""
		args := []string{
			cmdLdap,
			"members",
			flagLdapHost, server,
			flagLdapPort, fmt.Sprintf("%d", sslport),
			flagLdapTLS, boolTrue,
			flagLdapInsecure, boolTrue,
			flagLdapBindDN, LdapAdminUser,
			flagLdapBindPass, LdapAdminPassword,
			flagInfo,
			flagUnitTest,
			"-g", "ssh",
		}

		// write to Stdin
		_, _ = fmt.Fprintf(w, "%s\n", LdapAdminPassword)
		out, err = common.CmdRun(RootCmd, args)
		require.NoErrorf(t, err, "Command returned error: %s", err)
		t.Log(out)
		assert.Containsf(t, out, "Group: cn=ssh,ou=Groups,dc=example,dc=local", "Output not as expected")
		assert.Containsf(t, out, "Member: cn=test2", "Output not as expected")
	})
	_ = w.Close()
}

func TestPromptPassword(t *testing.T) {
	// redirect Stdin
	oldStdin := os.Stdin
	re, wr, _ := os.Pipe()
	inputReader = re
	// write to Stdin
	_, _ = wr.WriteString("test\n")
	// test promptPassword
	password, err := promptPassword("TestPromptPassword:")
	require.NoError(t, err, "PromptPassword should not return error")
	assert.Equal(t, testID, password, "PromptPassword should return test")
	// restore Stdin
	inputReader = oldStdin
	_ = wr.Close()
}
