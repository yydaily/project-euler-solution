#include <iostream>
#include <vector>

long long solve(int n) {
    const long long mod = 1001001011;
    int size = 1 << n;
    auto next = [&](int x) {
        int y = x >> (n-3);
        int bit = (y >> 2) & ((y >> 1) ^ y);
        return ((x << 1) & (size-1)) | bit;
    };
    std::vector<unsigned char> degree(size);
    std::vector<int> off(size, 1), on(size, 1);
    for (int x = 0; x < size; ++x) {
        int top = x >> (n-2);
        degree[x] = (top == 1 || top == 2) ? 1 : (x & 1 ? 0 : 2);
    }
    for (int start = 0; start < size; ++start) {
        int x = start;
        while (degree[x] == 0) {
            degree[x] = 3;  // processed, not a possible indegree
            int y = next(x);
            off[y] = 1LL*off[y]*(off[x]+on[x]) % mod;
            on[y] = 1LL*on[y]*off[x] % mod;
            --degree[y];
            x = y;
        }
    }

    // On a cycle the first and last boundary bits must agree.
    long long result = 1;
    for (int start = 0; start < size; ++start) {
        if (degree[start] != 1) continue;
        long long a = 1, b = 0, c = 0, d = 1;
        for (int x = start; degree[x] == 1; x = next(x)) {
            degree[x] = 0;
            long long newB = a*on[x] % mod, newD = c*on[x] % mod;
            a = (a+b)*off[x] % mod;
            c = (c+d)*off[x] % mod;
            b = newB;
            d = newD;
        }
        result = result*(a+d) % mod;
    }
    return result;
}

int main() {
    std::cout << solve(20) << '\n';
}
