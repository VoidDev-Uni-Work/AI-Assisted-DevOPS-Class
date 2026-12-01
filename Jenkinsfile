pipeline {
    agent any

    triggers {
        pollSCM('* * * * *')
    }

    tools { go "1.27.3" }

    stages {
        stage('Test') {
              steps {
                   sh "go test app/..."
              }
          }
          stage('Build') {
              steps {
                sh "go build app/main.go"
              }
          }
      }

}
