#!/usr/bin/env python3
"""
HashBurst HVM Framework - API Integration Tests

Tests both direct blockchain API (port 8002) and backend proxy API (port 8001).
"""

import requests
import sys
import json
import time


class HashburstAPITester:
    def __init__(self):
        self.backend_url = "http://localhost:8001"
        self.blockchain_url = "http://localhost:8002"
        self.hvm_url = "http://localhost:8181"
        self.tests_run = 0
        self.tests_passed = 0
        self.failed_tests = []

    def log_test(self, name, success, details=""):
        self.tests_run += 1
        if success:
            self.tests_passed += 1
            print(f"[PASS] {name}")
        else:
            print(f"[FAIL] {name} - {details}")
            self.failed_tests.append(f"{name}: {details}")

    def test_blockchain_core(self):
        """Test direct blockchain-core API endpoints (port 8002)."""
        print("\n-- Blockchain Core API (port 8002) --")

        # Status
        try:
            response = requests.get(f"{self.blockchain_url}/api/status", timeout=10)
            if response.status_code == 200:
                data = response.json()
                if all(k in data for k in ["success", "data"]):
                    bd = data["data"]
                    self.log_test("Blockchain Status", True)
                    print(f"   HVM Contracts: {bd.get('hvm_contracts')}")
                    print(f"   DEX Pools: {bd.get('dex_stats', {}).get('liquidity_pools')}")
                    print(f"   Active Shards: {bd.get('shard_stats', {}).get('total_shards')}")
                else:
                    self.log_test("Blockchain Status", False, "Missing fields in response")
            else:
                self.log_test("Blockchain Status", False, f"HTTP {response.status_code}")
        except Exception as e:
            self.log_test("Blockchain Status", False, str(e))

        # Contracts
        try:
            response = requests.get(f"{self.blockchain_url}/api/contracts", timeout=10)
            if response.status_code == 200:
                data = response.json()
                self.log_test("Blockchain Contracts", True)
                if "data" in data:
                    print(f"   Contracts: {len(data['data'])}")
            else:
                self.log_test("Blockchain Contracts", False, f"HTTP {response.status_code}")
        except Exception as e:
            self.log_test("Blockchain Contracts", False, str(e))

        # DEX pools
        try:
            response = requests.get(f"{self.blockchain_url}/api/dex/pools", timeout=10)
            if response.status_code == 200:
                self.log_test("DEX Pools", True)
            else:
                self.log_test("DEX Pools", False, f"HTTP {response.status_code}")
        except Exception as e:
            self.log_test("DEX Pools", False, str(e))

    def test_backend_proxy(self):
        """Test backend proxy API endpoints (port 8001)."""
        print("\n-- Backend Proxy API (port 8001) --")

        # Health
        try:
            response = requests.get(f"{self.backend_url}/api/", timeout=10)
            if response.status_code == 200 and response.json().get("message") == "Hello World":
                self.log_test("Backend Health", True)
            else:
                self.log_test("Backend Health", False, "Unexpected response")
        except Exception as e:
            self.log_test("Backend Health", False, str(e))

        # Blockchain status via proxy
        try:
            response = requests.get(f"{self.backend_url}/api/blockchain/status", timeout=10)
            if response.status_code == 200:
                self.log_test("Proxy - Blockchain Status", True)
            else:
                self.log_test("Proxy - Blockchain Status", False, f"HTTP {response.status_code}")
        except Exception as e:
            self.log_test("Proxy - Blockchain Status", False, str(e))

        # Contracts via proxy
        try:
            response = requests.get(f"{self.backend_url}/api/blockchain/contracts", timeout=10)
            if response.status_code == 200:
                self.log_test("Proxy - Contracts", True)
            else:
                self.log_test("Proxy - Contracts", False, f"HTTP {response.status_code}")
        except Exception as e:
            self.log_test("Proxy - Contracts", False, str(e))

        # DEX pools via proxy
        try:
            response = requests.get(f"{self.backend_url}/api/blockchain/dex/pools", timeout=10)
            if response.status_code == 200:
                self.log_test("Proxy - DEX Pools", True)
            else:
                self.log_test("Proxy - DEX Pools", False, f"HTTP {response.status_code}")
        except Exception as e:
            self.log_test("Proxy - DEX Pools", False, str(e))

    def test_hvm_framework(self):
        """Test standalone HVM framework (port 8181)."""
        print("\n-- Standalone HVM Framework (port 8181) --")

        # Health
        try:
            response = requests.get(f"{self.hvm_url}/health", timeout=10)
            if response.status_code == 200:
                data = response.json()
                self.log_test("HVM Health", True)
                print(f"   Contracts deployed: {data.get('contracts')}")
            else:
                self.log_test("HVM Health", False, f"HTTP {response.status_code}")
        except Exception as e:
            self.log_test("HVM Health", False, str(e))

        # Deploy HBT-20
        try:
            contract_data = {
                "type": "HBT-20",
                "owner": "0xTestAddress",
                "name": "TestToken",
                "symbol": "TTK"
            }
            response = requests.post(
                f"{self.hvm_url}/api/contracts",
                json=contract_data,
                timeout=10
            )
            if response.status_code in (200, 201):
                data = response.json()
                self.log_test("HVM Deploy HBT-20", True)
                print(f"   Contract address: {data.get('address')}")
            else:
                self.log_test("HVM Deploy HBT-20", False, f"HTTP {response.status_code}")
        except Exception as e:
            self.log_test("HVM Deploy HBT-20", False, str(e))

        # List contracts
        try:
            response = requests.get(f"{self.hvm_url}/api/contracts", timeout=10)
            if response.status_code == 200:
                self.log_test("HVM List Contracts", True)
                print(f"   Total contracts: {len(response.json())}")
            else:
                self.log_test("HVM List Contracts", False, f"HTTP {response.status_code}")
        except Exception as e:
            self.log_test("HVM List Contracts", False, str(e))

    def test_contract_deployment(self):
        """Test contract deployment via backend proxy."""
        print("\n-- Contract Deployment --")

        contract_data = {
            "creator": "0xTestUser",
            "tokenType": "HBT-20",
            "bytecode": f"test_bytecode_{int(time.time())}",
            "abi": "test_abi"
        }

        try:
            response = requests.post(
                f"{self.backend_url}/api/blockchain/contracts/deploy",
                json=contract_data,
                timeout=10
            )
            if response.status_code == 200:
                self.log_test("Contract Deployment (HBT-20)", True)
            else:
                self.log_test("Contract Deployment (HBT-20)", False,
                              f"HTTP {response.status_code} - {response.text[:100]}")
        except Exception as e:
            self.log_test("Contract Deployment (HBT-20)", False, str(e))

    def test_dex_swap(self):
        """Test DEX swap via backend proxy."""
        print("\n-- DEX Swap --")

        swap_data = {
            "poolId": "HBT-USDC",
            "userAddress": "0xTestUser",
            "tokenIn": "HBT",
            "amountIn": "10",
            "minAmountOut": "1"
        }

        try:
            response = requests.post(
                f"{self.backend_url}/api/blockchain/dex/swap",
                json=swap_data,
                timeout=10
            )
            if response.status_code == 200:
                self.log_test("DEX Swap", True)
            else:
                self.log_test("DEX Swap", False,
                              f"HTTP {response.status_code} - {response.text[:100]}")
        except Exception as e:
            self.log_test("DEX Swap", False, str(e))

    def test_mongodb(self):
        """Test MongoDB integration via status checks."""
        print("\n-- MongoDB Integration --")

        status_data = {"client_name": f"test_client_{int(time.time())}"}

        try:
            response = requests.post(
                f"{self.backend_url}/api/status",
                json=status_data,
                timeout=10
            )
            if response.status_code == 200:
                created_id = response.json().get("id")
                self.log_test("MongoDB - Create Status Check", True)
                print(f"   Created ID: {created_id}")

                response = requests.get(f"{self.backend_url}/api/status", timeout=10)
                if response.status_code == 200:
                    self.log_test("MongoDB - Retrieve Status Checks", True)
                    print(f"   Retrieved: {len(response.json())} records")
                else:
                    self.log_test("MongoDB - Retrieve Status Checks", False,
                                  f"HTTP {response.status_code}")
            else:
                self.log_test("MongoDB - Create Status Check", False,
                              f"HTTP {response.status_code}")
        except Exception as e:
            self.log_test("MongoDB - Create Status Check", False, str(e))

    def run_all_tests(self):
        print("HashBurst HVM Framework - API Integration Tests")
        print("=" * 55)

        self.test_blockchain_core()
        self.test_backend_proxy()
        self.test_hvm_framework()
        self.test_contract_deployment()
        self.test_dex_swap()
        self.test_mongodb()

        print("\n" + "=" * 55)
        print("TEST SUMMARY")
        print(f"Tests Run:    {self.tests_run}")
        print(f"Tests Passed: {self.tests_passed}")
        print(f"Tests Failed: {self.tests_run - self.tests_passed}")
        rate = (self.tests_passed / self.tests_run * 100) if self.tests_run > 0 else 0
        print(f"Success Rate: {rate:.1f}%")

        if self.failed_tests:
            print("\nFailed Tests:")
            for t in self.failed_tests:
                print(f"  - {t}")

        return self.tests_passed == self.tests_run


def main():
    tester = HashburstAPITester()
    success = tester.run_all_tests()
    return 0 if success else 1


if __name__ == "__main__":
    sys.exit(main())
