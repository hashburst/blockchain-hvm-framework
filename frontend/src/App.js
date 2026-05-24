import { useEffect, useState } from "react";
import "./App.css";
import { BrowserRouter, Routes, Route, Link, useLocation } from "react-router-dom";
import axios from "axios";

const BACKEND_URL = process.env.REACT_APP_BACKEND_URL;
const BLOCKCHAIN_API = `${BACKEND_URL}/api/blockchain`;

// Navigation Component
const Navigation = () => {
  const location = useLocation();
  
  return (
    <nav className="bg-black/20 backdrop-blur-lg border-b border-white/10">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="flex items-center justify-between h-16">
          <div className="flex items-center">
            <div className="flex-shrink-0">
              <h1 className="text-2xl font-bold text-white">🔗 Hashburst Blockchain</h1>
            </div>
          </div>
          <div className="flex space-x-4">
            <Link 
              to="/" 
              className={`px-3 py-2 rounded-md text-sm font-medium ${
                location.pathname === '/' ? 'text-white bg-purple-600' : 'text-gray-300 hover:text-white'
              }`}
            >
              Dashboard
            </Link>
            <Link 
              to="/contracts" 
              className={`px-3 py-2 rounded-md text-sm font-medium ${
                location.pathname === '/contracts' ? 'text-white bg-purple-600' : 'text-gray-300 hover:text-white'
              }`}
            >
              Smart Contracts
            </Link>
            <Link 
              to="/defi" 
              className={`px-3 py-2 rounded-md text-sm font-medium ${
                location.pathname === '/defi' ? 'text-white bg-purple-600' : 'text-gray-300 hover:text-white'
              }`}
            >
              DeFi
            </Link>
            <Link 
              to="/explorer" 
              className={`px-3 py-2 rounded-md text-sm font-medium ${
                location.pathname === '/explorer' ? 'text-white bg-purple-600' : 'text-gray-300 hover:text-white'
              }`}
            >
              Explorer
            </Link>
          </div>
        </div>
      </div>
    </nav>
  );
};

// Layout Component
const Layout = ({ children }) => {
  return (
    <div className="min-h-screen bg-gradient-to-br from-purple-900 via-blue-900 to-indigo-900">
      <Navigation />
      <main>{children}</main>
    </div>
  );
};

// Dashboard Component
const Dashboard = () => {
  const [blockchainStatus, setBlockchainStatus] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  const fetchBlockchainStatus = async () => {
    try {
      setLoading(true);
      const response = await axios.get(`${BLOCKCHAIN_API}/status`);
      setBlockchainStatus(response.data.data);
      setError(null);
    } catch (e) {
      console.error('Error fetching blockchain status:', e);
      setError('Unable to connect to blockchain API');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchBlockchainStatus();
    const interval = setInterval(fetchBlockchainStatus, 10000);
    return () => clearInterval(interval);
  }, []);

  if (loading && !blockchainStatus) {
    return (
      <div className="flex items-center justify-center min-h-screen">
        <div className="text-center">
          <div className="animate-spin rounded-full h-32 w-32 border-b-2 border-white mx-auto mb-4"></div>
          <p className="text-white text-xl">Loading Hashburst Blockchain...</p>
        </div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="flex items-center justify-center min-h-screen">
        <div className="text-center">
          <p className="text-red-400 text-xl mb-4">{error}</p>
          <button 
            onClick={fetchBlockchainStatus}
            className="px-6 py-2 bg-red-600 text-white rounded-lg hover:bg-red-700"
          >
            Retry Connection
          </button>
        </div>
      </div>
    );
  }

  return (
    <div className="py-12">
      {/* Hero Section */}
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="text-center mb-12">
          <h1 className="text-4xl font-extrabold text-white sm:text-5xl md:text-6xl">
            <span className="block">Next Generation</span>
            <span className="block text-transparent bg-clip-text bg-gradient-to-r from-purple-400 to-pink-400">
              Blockchain Platform
            </span>
          </h1>
          <p className="mt-3 text-base text-gray-300 sm:mt-5 sm:text-lg md:mt-5 md:text-xl">
            Featuring HVM (Hashburst Virtual Machine), native token standards (HBT-20/721), 
            advanced scalability with sharding, sidechains, state channels, and comprehensive DeFi protocols.
          </p>
          <div className="mt-5 sm:mt-8">
            <button
              onClick={fetchBlockchainStatus}
              className="px-8 py-3 bg-gradient-to-r from-purple-600 to-indigo-600 text-white rounded-md hover:from-purple-700 hover:to-indigo-700"
            >
              🔄 Refresh Status
            </button>
          </div>
        </div>

        {/* Stats Grid */}
        {blockchainStatus && (
          <>
            <div className="text-center mb-8">
              <h2 className="text-3xl font-extrabold text-white">Real-time Blockchain Metrics</h2>
            </div>

            {/* Main Stats */}
            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
              <div className="bg-white/10 backdrop-blur-lg rounded-lg p-6 border border-white/20">
                <div className="flex items-center">
                  <div className="flex-shrink-0">
                    <div className="flex items-center justify-center h-8 w-8 rounded-md bg-purple-500 text-white">📄</div>
                  </div>
                  <div className="ml-5">
                    <dt className="text-sm font-medium text-gray-300">HVM Contracts</dt>
                    <dd className="text-lg font-medium text-white">{blockchainStatus.hvm_contracts}</dd>
                  </div>
                </div>
              </div>

              <div className="bg-white/10 backdrop-blur-lg rounded-lg p-6 border border-white/20">
                <div className="flex items-center">
                  <div className="flex-shrink-0">
                    <div className="flex items-center justify-center h-8 w-8 rounded-md bg-blue-500 text-white">🧩</div>
                  </div>
                  <div className="ml-5">
                    <dt className="text-sm font-medium text-gray-300">Active Shards</dt>
                    <dd className="text-lg font-medium text-white">{blockchainStatus.shard_stats.total_shards}</dd>
                  </div>
                </div>
              </div>

              <div className="bg-white/10 backdrop-blur-lg rounded-lg p-6 border border-white/20">
                <div className="flex items-center">
                  <div className="flex-shrink-0">
                    <div className="flex items-center justify-center h-8 w-8 rounded-md bg-green-500 text-white">⛓️</div>
                  </div>
                  <div className="ml-5">
                    <dt className="text-sm font-medium text-gray-300">Sidechains</dt>
                    <dd className="text-lg font-medium text-white">{blockchainStatus.sidechain_stats.total_sidechains}</dd>
                  </div>
                </div>
              </div>

              <div className="bg-white/10 backdrop-blur-lg rounded-lg p-6 border border-white/20">
                <div className="flex items-center">
                  <div className="flex-shrink-0">
                    <div className="flex items-center justify-center h-8 w-8 rounded-md bg-yellow-500 text-white">🥩</div>
                  </div>
                  <div className="ml-5">
                    <dt className="text-sm font-medium text-gray-300">Validators</dt>
                    <dd className="text-lg font-medium text-white">{blockchainStatus.staking_stats.active_validators}</dd>
                  </div>
                </div>
              </div>
            </div>

            {/* DeFi Stats */}
            <div className="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
              <div className="bg-gradient-to-r from-purple-600/20 to-indigo-600/20 backdrop-blur-lg rounded-lg p-6 border border-purple-400/30">
                <h3 className="text-lg font-medium text-purple-200 mb-4">💱 DEX Statistics</h3>
                <div className="space-y-2">
                  <div className="flex justify-between">
                    <span className="text-gray-300">Liquidity Pools:</span>
                    <span className="text-white font-medium">{blockchainStatus.dex_stats.liquidity_pools}</span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-gray-300">Total Trades:</span>
                    <span className="text-white font-medium">{blockchainStatus.dex_stats.total_trades}</span>
                  </div>
                </div>
              </div>

              <div className="bg-gradient-to-r from-blue-600/20 to-cyan-600/20 backdrop-blur-lg rounded-lg p-6 border border-blue-400/30">
                <h3 className="text-lg font-medium text-blue-200 mb-4">🏦 Lending Protocol</h3>
                <div className="space-y-2">
                  <div className="flex justify-between">
                    <span className="text-gray-300">Markets:</span>
                    <span className="text-white font-medium">{blockchainStatus.lending_stats.total_markets}</span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-gray-300">Active Users:</span>
                    <span className="text-white font-medium">{blockchainStatus.lending_stats.active_users}</span>
                  </div>
                </div>
              </div>

              <div className="bg-gradient-to-r from-green-600/20 to-emerald-600/20 backdrop-blur-lg rounded-lg p-6 border border-green-400/30">
                <h3 className="text-lg font-medium text-green-200 mb-4">🥩 Staking Protocol</h3>
                <div className="space-y-2">
                  <div className="flex justify-between">
                    <span className="text-gray-300">Total Staked:</span>
                    <span className="text-white font-medium">{blockchainStatus.staking_stats.total_staked?.toString()}</span>
                  </div>
                  <div className="flex justify-between">
                    <span className="text-gray-300">Reward Rate:</span>
                    <span className="text-white font-medium">{blockchainStatus.staking_stats.reward_rate / 100}%</span>
                  </div>
                </div>
              </div>
            </div>

            {/* Live Status */}
            <div className="bg-green-500/20 backdrop-blur-lg rounded-lg p-4 border border-green-400/30">
              <div className="flex items-center">
                <div className="w-3 h-3 bg-green-400 rounded-full animate-pulse mr-3"></div>
                <p className="text-green-200">
                  ✅ Blockchain is running successfully • Last updated: {new Date(blockchainStatus.timestamp).toLocaleString()}
                </p>
              </div>
            </div>
          </>
        )}
      </div>
    </div>
  );
};

const ContractsPage = () => {
  const [contracts, setContracts] = useState([]);
  const [loading, setLoading] = useState(true);
  const [deploying, setDeploying] = useState(false);
  const [deployForm, setDeployForm] = useState({
    creator: '0xUser1',
    tokenType: 'HBT-20',
    bytecode: 'demo_bytecode',
    abi: 'demo_abi'
  });

  const fetchContracts = async () => {
    try {
      const response = await axios.get(`${BLOCKCHAIN_API}/contracts`);
      setContracts(Object.entries(response.data.data || {}));
    } catch (error) {
      console.error('Error fetching contracts:', error);
    } finally {
      setLoading(false);
    }
  };

  const deployContract = async (e) => {
    e.preventDefault();
    setDeploying(true);
    try {
      await axios.post(`${BLOCKCHAIN_API}/contracts/deploy`, deployForm);
      await fetchContracts();
      alert('Contract deployed successfully!');
    } catch (error) {
      alert('Error deploying contract: ' + error.message);
    } finally {
      setDeploying(false);
    }
  };

  useEffect(() => {
    fetchContracts();
  }, []);

  return (
    <div className="py-12">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="text-center mb-12">
          <h1 className="text-4xl font-extrabold text-white">Smart Contracts</h1>
          <p className="mt-4 text-xl text-gray-300">Manage and deploy HVM smart contracts</p>
        </div>

        {/* Deploy New Contract */}
        <div className="bg-white/10 backdrop-blur-lg rounded-lg p-6 border border-white/20 mb-8">
          <h2 className="text-2xl font-bold text-white mb-4">Deploy New Contract</h2>
          <form onSubmit={deployContract} className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium text-gray-300 mb-2">Creator Address</label>
              <input
                type="text"
                value={deployForm.creator}
                onChange={(e) => setDeployForm({...deployForm, creator: e.target.value})}
                className="w-full px-3 py-2 bg-black/30 border border-gray-600 rounded-md text-white"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-300 mb-2">Token Type</label>
              <select
                value={deployForm.tokenType}
                onChange={(e) => setDeployForm({...deployForm, tokenType: e.target.value})}
                className="w-full px-3 py-2 bg-black/30 border border-gray-600 rounded-md text-white"
              >
                <option value="HBT-20">HBT-20 (Fungible Token)</option>
                <option value="HBT-721">HBT-721 (NFT)</option>
                <option value="">Generic Contract</option>
              </select>
            </div>
            <div className="md:col-span-2">
              <button
                type="submit"
                disabled={deploying}
                className="px-6 py-2 bg-purple-600 text-white rounded-lg hover:bg-purple-700 disabled:opacity-50"
              >
                {deploying ? 'Deploying...' : 'Deploy Contract'}
              </button>
            </div>
          </form>
        </div>

        {/* Contracts List */}
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
          {contracts.map(([address, contract]) => (
            <div key={address} className="bg-white/10 backdrop-blur-lg rounded-lg p-6 border border-white/20">
              <div className="flex items-center justify-between mb-4">
                <h3 className="text-lg font-medium text-white">
                  {contract.TokenType || 'Generic Contract'}
                </h3>
                <span className="px-2 py-1 bg-green-500/20 text-green-300 text-xs rounded-full">
                  Active
                </span>
              </div>
              <div className="space-y-2 text-sm">
                <div>
                  <span className="text-gray-400">Address:</span>
                  <p className="text-white font-mono text-xs break-all">{address}</p>
                </div>
                <div>
                  <span className="text-gray-400">Creator:</span>
                  <p className="text-white font-mono text-xs">{contract.Creator}</p>
                </div>
                <div>
                  <span className="text-gray-400">Created:</span>
                  <p className="text-white text-xs">{new Date(contract.CreatedAt).toLocaleString()}</p>
                </div>
              </div>
            </div>
          ))}
        </div>

        {loading && (
          <div className="text-center py-12">
            <div className="animate-spin rounded-full h-32 w-32 border-b-2 border-white mx-auto"></div>
            <p className="text-white mt-4">Loading contracts...</p>
          </div>
        )}
      </div>
    </div>
  );
};

// DeFi Page  
const DeFiPage = () => {
  const [activeTab, setActiveTab] = useState('dex');
  const [dexStats, setDexStats] = useState(null);
  const [swapForm, setSwapForm] = useState({
    poolId: 'HBT-USDC',
    userAddress: '0xUser1',
    tokenIn: 'HBT',
    amountIn: '100',
    minAmountOut: '1'
  });

  const fetchDEXStats = async () => {
    try {
      const response = await axios.get(`${BLOCKCHAIN_API}/dex/pools`);
      setDexStats(response.data.data);
    } catch (error) {
      console.error('Error fetching DEX stats:', error);
    }
  };

  const performSwap = async (e) => {
    e.preventDefault();
    try {
      const response = await axios.post(`${BLOCKCHAIN_API}/dex/swap`, swapForm);
      alert(`Swap successful! Received: ${response.data.data.amount_out} tokens`);
      fetchDEXStats();
    } catch (error) {
      alert('Swap failed: ' + (error.response?.data?.error || error.message));
    }
  };

  useEffect(() => {
    fetchDEXStats();
  }, []);

  return (
    <div className="py-12">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="text-center mb-12">
          <h1 className="text-4xl font-extrabold text-white">DeFi Protocols</h1>
          <p className="mt-4 text-xl text-gray-300">Decentralized Exchange, Lending & Staking</p>
        </div>

        {/* Tabs */}
        <div className="flex space-x-1 bg-white/10 backdrop-blur-lg rounded-lg p-1 mb-8">
          {['dex', 'lending', 'staking'].map((tab) => (
            <button
              key={tab}
              onClick={() => setActiveTab(tab)}
              className={`flex-1 py-2 px-4 rounded-md text-sm font-medium transition-colors ${
                activeTab === tab
                  ? 'bg-purple-600 text-white'
                  : 'text-gray-300 hover:text-white'
              }`}
            >
              {tab.toUpperCase()}
            </button>
          ))}
        </div>

        {/* DEX Tab */}
        {activeTab === 'dex' && (
          <div className="space-y-8">
            <div className="bg-white/10 backdrop-blur-lg rounded-lg p-6 border border-white/20">
              <h2 className="text-2xl font-bold text-white mb-4">💱 Token Swap</h2>
              <form onSubmit={performSwap} className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div>
                  <label className="block text-sm font-medium text-gray-300 mb-2">Pool ID</label>
                  <input
                    type="text"
                    value={swapForm.poolId}
                    onChange={(e) => setSwapForm({...swapForm, poolId: e.target.value})}
                    className="w-full px-3 py-2 bg-black/30 border border-gray-600 rounded-md text-white"
                  />
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-300 mb-2">Your Address</label>
                  <input
                    type="text"
                    value={swapForm.userAddress}
                    onChange={(e) => setSwapForm({...swapForm, userAddress: e.target.value})}
                    className="w-full px-3 py-2 bg-black/30 border border-gray-600 rounded-md text-white"
                  />
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-300 mb-2">Token In</label>
                  <select
                    value={swapForm.tokenIn}
                    onChange={(e) => setSwapForm({...swapForm, tokenIn: e.target.value})}
                    className="w-full px-3 py-2 bg-black/30 border border-gray-600 rounded-md text-white"
                  >
                    <option value="HBT">HBT</option>
                    <option value="USDC">USDC</option>
                  </select>
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-300 mb-2">Amount In</label>
                  <input
                    type="number"
                    value={swapForm.amountIn}
                    onChange={(e) => setSwapForm({...swapForm, amountIn: e.target.value})}
                    className="w-full px-3 py-2 bg-black/30 border border-gray-600 rounded-md text-white"
                  />
                </div>
                <div className="md:col-span-2">
                  <button
                    type="submit"
                    className="px-6 py-2 bg-purple-600 text-white rounded-lg hover:bg-purple-700"
                  >
                    Perform Swap
                  </button>
                </div>
              </form>
            </div>

            {dexStats && (
              <div className="bg-white/10 backdrop-blur-lg rounded-lg p-6 border border-white/20">
                <h3 className="text-xl font-bold text-white mb-4">DEX Statistics</h3>
                <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                  <div className="text-center">
                    <p className="text-2xl font-bold text-purple-400">{dexStats.liquidity_pools}</p>
                    <p className="text-gray-300">Liquidity Pools</p>
                  </div>
                  <div className="text-center">
                    <p className="text-2xl font-bold text-blue-400">{dexStats.total_trades}</p>
                    <p className="text-gray-300">Total Trades</p>
                  </div>
                  <div className="text-center">
                    <p className="text-2xl font-bold text-green-400">{dexStats.total_liquidity}</p>
                    <p className="text-gray-300">Total Liquidity</p>
                  </div>
                </div>
              </div>
            )}
          </div>
        )}

        {/* Lending Tab */}
        {activeTab === 'lending' && (
          <div className="bg-white/10 backdrop-blur-lg rounded-lg p-6 border border-white/20">
            <h2 className="text-2xl font-bold text-white mb-4">🏦 Lending Protocol</h2>
            <p className="text-gray-300 mb-4">
              Supply tokens to earn interest or borrow against your collateral.
            </p>
            <div className="text-center py-8">
              <p className="text-gray-400">Lending interface coming soon...</p>
            </div>
          </div>
        )}

        {/* Staking Tab */}
        {activeTab === 'staking' && (
          <div className="bg-white/10 backdrop-blur-lg rounded-lg p-6 border border-white/20">
            <h2 className="text-2xl font-bold text-white mb-4">🥩 Staking Protocol</h2>
            <p className="text-gray-300 mb-4">
              Stake tokens to secure the network and earn rewards.
            </p>
            <div className="text-center py-8">
              <p className="text-gray-400">Staking interface coming soon...</p>
            </div>
          </div>
        )}
      </div>
    </div>
  );
};

// Explorer Page
const ExplorerPage = () => {
  return (
    <div className="py-12">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="text-center mb-12">
          <h1 className="text-4xl font-extrabold text-white">Blockchain Explorer</h1>
          <p className="mt-4 text-xl text-gray-300">Explore blocks, transactions, and network activity</p>
        </div>
        
        <div className="bg-white/10 backdrop-blur-lg rounded-lg p-6 border border-white/20">
          <div className="text-center py-12">
            <p className="text-gray-400 text-lg">Explorer interface coming soon...</p>
            <p className="text-gray-400 mt-2">Will feature block history, transaction details, and network analytics</p>
          </div>
        </div>
      </div>
    </div>
  );
};

function App() {
  return (
    <BrowserRouter>
      <Layout>
        <Routes>
          <Route path="/" element={<Dashboard />} />
          <Route path="/contracts" element={<ContractsPage />} />
          <Route path="/defi" element={<DeFiPage />} />
          <Route path="/explorer" element={<ExplorerPage />} />
        </Routes>
      </Layout>
    </BrowserRouter>
  );
}

export default App;