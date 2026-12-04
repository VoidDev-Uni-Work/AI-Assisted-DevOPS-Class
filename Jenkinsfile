pipeline {
    agent any

    triggers {
        pollSCM('* * * * *')
    }

    tools {
        go "1.27.3"
    }

    environment {
        // Replace with the address of the machine Ansible should deploy to.
        TARGET_HOST = '127.0.0.1'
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
                    sh '''
                        ansible-playbook \
                            --inventory hosts.ini \
                            --private-key "$SSH_KEY" \
                            --user "$SSH_USER" \
                            --extra-vars "ansible_host=$TARGET_HOST" \
                            playbook.yml
                    '''
                }
            }
        }
    }
}
