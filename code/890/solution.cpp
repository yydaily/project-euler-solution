#include <iostream>
#include <algorithm>
#include <vector>
int solve() {
    constexpr int mod = 1000000007;
    std::vector<int> bits{1};
    for (int i = 0; i < 777; ++i) {
        int carry = 0;
        for (int& bit : bits) {
            carry += 7*bit;
            bit = carry & 1;
            carry >>= 1;
        }
        while (carry) {
            bits.push_back(carry & 1);
            carry >>= 1;
        }
    }
    int size = bits.size();
    std::vector<long long> poly(size+1), choose(size+1), next(size+1);
    poly[0] = choose[0] = 1;
    for (int s = 1; s <= size; ++s) {
        for (int j = s; j > 0; --j)
            choose[j] = (choose[j] + choose[j-1]) % mod;
        for (int j = 0; j < s; ++j) {
            int k = 2*j + bits[s-1];
            int lo = std::max(0, k-s), hi = std::min(k+1, s);
            long long sum = 0;
            for (int i = lo; i < hi; ++i) {
                sum += poly[i] * choose[k-i];
                if ((i & 7) == 7) sum %= mod;
            }
            next[j] = sum % mod;
        }
        poly.swap(next);
    }
    return (int)poly[0];
}

int main() {
    std::cout << solve() << '\n';
}
