import React, { useState, useEffect, useRef } from 'react';
import { Layout, Input, Button, List, Avatar, Typography, Space, message, Card, Spin } from 'antd';
import { SendOutlined, UserOutlined, RobotOutlined, PlusOutlined } from '@ant-design/icons';
import { api } from '../utils/api';
import { useAuth } from '../contexts/AuthContext';

const { Header, Sider, Content } = Layout;
const { TextArea } = Input;
const { Title, Text } = Typography;

interface Message {
  id: number;
  role: 'user' | 'assistant';
  content: string;
  created_at: string;
  token_count?: number;
  model?: string;
}

interface Conversation {
  id: number;
  title: string;
  model: string;
  created_at: string;
  updated_at: string;
  user_id?: number;
  team_id?: number;
}

const Chat: React.FC = () => {
  const { user, logout } = useAuth();
  const [conversations, setConversations] = useState<Conversation[]>([]);
  const [currentConversation, setCurrentConversation] = useState<Conversation | null>(null);
  const [messages, setMessages] = useState<Message[]>([]);
  const [inputValue, setInputValue] = useState('');
  const [loading, setLoading] = useState(false);
  const [sending, setSending] = useState(false);
  const messagesEndRef = useRef<HTMLDivElement>(null);

  // 获取对话列表
  const fetchConversations = async () => {
    try {
      const response = await api.get('/conversations');
      const conversations = response.data.conversations.map((conv: any) => ({
        ...conv,
        id: Number(conv.id) // 确保ID是数字类型
      }));
      setConversations(conversations);
    } catch (error) {
      message.error('获取对话列表失败');
    }
  };

  // 获取对话消息
  const fetchMessages = async (conversationId: number) => {
    try {
      const response = await api.get(`/conversations/${conversationId}/messages`);
      const messages = response.data.messages.map((msg: any) => ({
        ...msg,
        id: Number(msg.id) // 确保ID是数字类型
      }));
      setMessages(messages);
    } catch (error) {
      message.error('获取消息失败');
    }
  };

  // 创建新对话
  const createConversation = async () => {
    try {
      const response = await api.post('/conversations', {
        title: '新对话',
        model: 'doubao-pro-4k'
      });
      const newConversation = {
        ...response.data.conversation,
        id: Number(response.data.conversation.id) // 确保ID是数字类型
      };
      setConversations([newConversation, ...conversations]);
      setCurrentConversation(newConversation);
      setMessages([]);
    } catch (error) {
      message.error('创建对话失败');
    }
  };

  // 发送消息
  const sendMessage = async () => {
    if (!inputValue.trim() || !currentConversation) return;

    const userMessage = {
      id: Date.now(), // 临时ID
      role: 'user' as const,
      content: inputValue.trim(),
      created_at: new Date().toISOString()
    };

    setMessages(prev => [...prev, userMessage]);
    setInputValue('');
    setSending(true);

    try {
      const response = await api.post(`/conversations/${currentConversation.id}/chat`, {
        message: userMessage.content,
        stream: false
      });

      const { ai_message } = response.data;
      setMessages(prev => [...prev, {
        id: Number(ai_message.id), // 确保ID是数字类型
        role: 'assistant',
        content: ai_message.content,
        created_at: ai_message.created_at,
        token_count: ai_message.token_count,
        model: ai_message.model
      }]);

      // 更新对话列表
      fetchConversations();
    } catch (error: any) {
      message.error(error.response?.data?.error || '发送消息失败');
    } finally {
      setSending(false);
    }
  };

  // 选择对话
  const selectConversation = (conversation: Conversation) => {
    setCurrentConversation(conversation);
    fetchMessages(conversation.id);
  };

  // 滚动到底部
  const scrollToBottom = () => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  };

  useEffect(() => {
    fetchConversations();
  }, []);

  useEffect(() => {
    scrollToBottom();
  }, [messages]);

  const handleKeyPress = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      sendMessage();
    }
  };

  return (
    <Layout style={{ height: '100vh' }}>
      <Sider width={300} style={{ background: '#fff' }}>
        <div style={{ padding: '16px', borderBottom: '1px solid #f0f0f0' }}>
          <Space>
            <Button 
              type="primary" 
              icon={<PlusOutlined />} 
              onClick={createConversation}
              style={{ width: '100%' }}
            >
              新建对话
            </Button>
          </Space>
        </div>
        
        <div style={{ padding: '8px' }}>
          <List
            dataSource={conversations}
            renderItem={(conversation) => (
              <List.Item
                style={{
                  cursor: 'pointer',
                  padding: '12px',
                  borderRadius: '6px',
                  marginBottom: '4px',
                  background: currentConversation?.id === conversation.id ? '#e6f7ff' : 'transparent'
                }}
                onClick={() => selectConversation(conversation)}
              >
                <List.Item.Meta
                  title={
                    <Text ellipsis style={{ fontSize: '14px' }}>
                      {conversation.title}
                    </Text>
                  }
                  description={
                    <Text type="secondary" style={{ fontSize: '12px' }}>
                      {new Date(conversation.updated_at).toLocaleString()}
                    </Text>
                  }
                />
              </List.Item>
            )}
          />
        </div>
      </Sider>

      <Layout>
        <Header style={{ background: '#fff', padding: '0 24px', borderBottom: '1px solid #f0f0f0' }}>
          <Space style={{ width: '100%', justifyContent: 'space-between' }}>
            <div>
              <Title level={4} style={{ margin: 0 }}>
                {currentConversation?.title || '选择对话'}
              </Title>
              <Text type="secondary">
                {currentConversation?.model || ''}
              </Text>
            </div>
            <Space>
              <Text>欢迎，{user?.username}</Text>
              <Button onClick={logout}>退出</Button>
            </Space>
          </Space>
        </Header>

        <Content style={{ display: 'flex', flexDirection: 'column' }}>
          <div style={{ flex: 1, overflow: 'auto', padding: '16px' }}>
            {messages.length === 0 ? (
              <div style={{ 
                display: 'flex', 
                justifyContent: 'center', 
                alignItems: 'center', 
                height: '100%',
                color: '#999'
              }}>
                开始新的对话吧！
              </div>
            ) : (
              <div>
                {messages.map((msg) => (
                  <div
                    key={msg.id}
                    style={{
                      display: 'flex',
                      marginBottom: '16px',
                      justifyContent: msg.role === 'user' ? 'flex-end' : 'flex-start'
                    }}
                  >
                    <div
                      style={{
                        maxWidth: '70%',
                        display: 'flex',
                        alignItems: 'flex-start',
                        gap: '8px'
                      }}
                    >
                      {msg.role === 'assistant' && (
                        <Avatar icon={<RobotOutlined />} style={{ background: '#1890ff' }} />
                      )}
                      <Card
                        size="small"
                        style={{
                          background: msg.role === 'user' ? '#1890ff' : '#f5f5f5',
                          color: msg.role === 'user' ? 'white' : 'black',
                          border: 'none'
                        }}
                      >
                        <div style={{ whiteSpace: 'pre-wrap' }}>{msg.content}</div>
                      </Card>
                      {msg.role === 'user' && (
                        <Avatar icon={<UserOutlined />} style={{ background: '#52c41a' }} />
                      )}
                    </div>
                  </div>
                ))}
                {sending && (
                  <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
                    <Avatar icon={<RobotOutlined />} style={{ background: '#1890ff' }} />
                    <Card size="small" style={{ background: '#f5f5f5' }}>
                      <Spin size="small" />
                      <span style={{ marginLeft: '8px' }}>AI正在思考中...</span>
                    </Card>
                  </div>
                )}
                <div ref={messagesEndRef} />
              </div>
            )}
          </div>

          <div style={{ padding: '16px', borderTop: '1px solid #f0f0f0', background: '#fff' }}>
            <Space.Compact style={{ width: '100%' }}>
              <TextArea
                value={inputValue}
                onChange={(e) => setInputValue(e.target.value)}
                onKeyPress={handleKeyPress}
                placeholder="输入您的问题..."
                autoSize={{ minRows: 1, maxRows: 4 }}
                style={{ flex: 1 }}
              />
              <Button
                type="primary"
                icon={<SendOutlined />}
                onClick={sendMessage}
                loading={sending}
                disabled={!inputValue.trim() || !currentConversation}
              >
                发送
              </Button>
            </Space.Compact>
          </div>
        </Content>
      </Layout>
    </Layout>
  );
};

export default Chat;
