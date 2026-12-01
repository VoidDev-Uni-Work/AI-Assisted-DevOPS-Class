pipeline {
    agent any

    triggers {
        pollSCM('* * * * *')
    }

    tools { go "1.27.3" }

    stages {
        stage('Build') {
            steps { sh "go build app/main.go" }
        }
    }
}
