pipeline {
    agent any

    triggers {
        pollSCM('* * * * *')
    }

    tools { go "1.27.3" }

    stages {
        stage('Test') {
            steps {
                sh "go test ./..."
            }
        }
        stage('Build') {
            steps {
                sh "go build -o app-server main.go"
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
                        scp -i $SSH_KEY main $SSH_USER@target:~
                        ssh -i $SSH_KEY $SSH_USER@target 'sudo systemctl restart main.service'
                    '''
                }
            }
        }
        stage('Playbook'){
            steps {
                sh "ansible-playbook --inventory hosts.ini playbook.yml"
            }
        }
    }
}
