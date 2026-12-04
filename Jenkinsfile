pipeline {
    agent any

    triggers {
        pollSCM('* * * * *')
    }

    tools {
        go "1.27.3"
    }

    stages {
        stage('Test') {
            steps {
                sh 'go test ./...'
            }
        }

        stage('Build') {
            steps {
                // The playbook copies this workspace artifact to the target.
                sh 'go build -o main main.go'
            }
        }

        stage('Deploy') {
            steps {
                withCredentials([sshUserPrivateKey(
                    credentialsId: 'target-ssh',
                    keyFileVariable: 'SSH_KEY',
                    usernameVariable: 'SSH_USER'
                )]) {
                    // Extra vars override the manual-run key path in hosts.ini.
                    // Single quotes keep credential expansion in the shell.
                    sh 'ansible-playbook -i hosts.ini --private-key="$SSH_KEY" --user="$SSH_USER" --extra-vars "ansible_ssh_private_key_file=$SSH_KEY" playbook.yml'
                }
            }
        }
    }
}
