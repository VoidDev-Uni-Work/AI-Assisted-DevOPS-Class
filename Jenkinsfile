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
        stage('Playbook'){
            steps {
                sh "ansible-playbook --inventory hosts.ini playbook.yml"
            }
        }
    }
}
