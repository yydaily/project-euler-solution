#include <iostream>
#include <vector>
#include <algorithm>
using namespace std;

constexpr int mod = 10000019;

long long divisible(int length) {
    vector<int> ten(length);
    ten[0] = 1;
    for (int i = 1; i < length; i++) {
        ten[i] = ten[i - 1] * 10 % mod;
    }
    vector<long long> ways(mod);
    vector<long long> next(mod);
    ways[0] = 1;
    for (int i = 0; i < (length + 1) / 2; i++) {
        int j = length - 1 - i;
        int weight = ten[i];
        if (i != j) {
            weight = (weight + ten[j]) % mod;
        }
        // 沿余数环移动一个权重，长度为 10 的窗口对应数字 0 至 9。
        int add = 0;
        int remove = (mod - (10 * weight) % mod) % mod;
        long long window = 0LL;
        for (int digit = 1; digit < 11; digit++) {
            window += ways[(mod - (digit * weight) % mod) % mod];
        }
        for (int k = 0; k < mod; k++) {
            window += ways[add] - ways[remove];
            next[add] = window;
            add += weight;
            remove += weight;
            if (add >= mod) {
                add -= mod;
            }
            if (remove >= mod) {
                remove -= mod;
            }
        }
        swap(ways, next);
    }
    return ways[0];
}

int main() {
    // 不足位数的同奇偶回文可以在两端补零，除去两次计入的全零串。
    cout << divisible(31) + divisible(32) - 2 << "\n";
}
