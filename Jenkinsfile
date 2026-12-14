pipeline {
    agent any

    options {
        disableConcurrentBuilds()
        timeout(time: 10, unit: 'MINUTES')
    }

    tools {
        go "1.27.3"
    }

    parameters {
        string(
            name: 'EC2_HOST',
            defaultValue: '',
            description: 'Public IPv4 address of the Ubuntu EC2 instance'
        )
    }

    environment {
        AWS_SSH_CREDENTIAL_ID = 'aws-ec2-deploy-key'
    }

    stages {
        stage('Test') {
            steps {
                sh 'go test ./...'
            }
        }

        stage('Build Linux Binary') {
            steps {
                sh 'CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o myapp .'
            }
        }

        stage('Deploy to EC2') {
            steps {
                script {
                    if (!(params.EC2_HOST ==~ /^[0-9]{1,3}(\.[0-9]{1,3}){3}$/)) {
                        error('EC2_HOST must be the public IPv4 address of the EC2 instance.')
                    }
                }

                withCredentials([sshUserPrivateKey(
                    credentialsId: "${AWS_SSH_CREDENTIAL_ID}",
                    keyFileVariable: 'EC2_SSH_KEY',
                    usernameVariable: 'EC2_SSH_USER'
                )]) {
                    sh '''
                        set -eu
                        SSH_OPTIONS="-o BatchMode=yes -o ConnectTimeout=10 -o StrictHostKeyChecking=accept-new"

                        scp $SSH_OPTIONS -i "$EC2_SSH_KEY" myapp myapp.service \
                            "$EC2_SSH_USER@$EC2_HOST:/tmp/"

                        ssh $SSH_OPTIONS -i "$EC2_SSH_KEY" "$EC2_SSH_USER@$EC2_HOST" 'set -eu
                            getent group myapp >/dev/null || sudo groupadd --system myapp
                            id -u myapp >/dev/null 2>&1 || sudo useradd --system --gid myapp --no-create-home --home-dir /nonexistent --shell /usr/sbin/nologin myapp
                            sudo install -d -o root -g root -m 0755 /opt/myapp
                            sudo install -o root -g root -m 0755 /tmp/myapp /opt/myapp/myapp
                            sudo install -o root -g root -m 0644 /tmp/myapp.service /etc/systemd/system/myapp.service
                            sudo systemctl daemon-reload
                            sudo systemctl enable myapp.service
                            sudo systemctl restart myapp.service
                            sudo systemctl is-active --quiet myapp.service
                        '

                        curl --fail --silent --show-error \
                            --retry 12 --retry-delay 5 --retry-connrefused --max-time 10 \
                            "http://${EC2_HOST}:4444/" -o response.json
                        grep -Eq '"Name":"Hello","Description":"World","Url":' response.json
                    '''
                }
            }
        }
    }

    post {
        always {
            sh 'rm -f myapp response.json'
        }
    }
}
