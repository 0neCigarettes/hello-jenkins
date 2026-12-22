pipeline {
  agent any
  options {
    skipDefaultCheckout()
    disableConcurrentBuilds()
    timeout(time: 15, unit: 'MINUTES')
  }
  triggers { githubPush() }
  environment {
    IMAGE   = "bramkrisna16/hello-jenkins:${env.BUILD_NUMBER}"
    SERVER2 = 'deploy@app-server'
  }
  stages {
    stage('Clone') {
      steps { checkout scm }
    }
    stage('Build') {
      steps { sh 'docker build -t $IMAGE .' }
    }
    stage('Push') {
      steps {
        withCredentials([usernamePassword(credentialsId: 'dockerhub-login',
            usernameVariable: 'USER', passwordVariable: 'PASS')]) {
          sh 'echo "$PASS" | docker login -u "$USER" --password-stdin'
          sh 'docker push $IMAGE'
        }
      }
    }
    stage('Deploy') {
      steps {
        sshagent(credentials: ['ssh-key-server2']) {
          sh '''
            ssh -o StrictHostKeyChecking=accept-new $SERVER2 \
              "docker pull $IMAGE && (docker rm -f hello-jenkins || true) && docker run -d --name hello-jenkins --restart unless-stopped -p 80:8080 $IMAGE"
          '''
        }
      }
    }
  }
  post {
    always { sh 'docker logout' }
  }
}
