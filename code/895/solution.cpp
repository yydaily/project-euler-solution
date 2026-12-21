#include <iostream>
#include <vector>
using Int = long long;
constexpr Int mod = 989898989;

Int triangle(Int n) {
    return n > 0 ? n*(n+1)/2 : 0;
}

Int solve(int m) {
    std::vector<Int> powers(m+1), zero(m+2), one(m+2);
    powers[0] = 1;
    for (int i = 1; i <= m; ++i) powers[i] = 2*powers[i-1] % mod;
    Int total = triangle(m-1);
    for (int len = 1; len < m; ++len)
        total = (total + powers[len]*triangle(m-len-1)) % mod;

    zero[0] = one[0] = 1;
    for (int s = 1; s < m-1; ++s) {
        int carry = 1 - s%2, target = (s+1-3*carry)/2;
        Int ways = carry == 1 ? one[target] : zero[target];
        Int weight = 0;
        for (int d = 1; d < m-s; ++d) {
            Int r = m-s-d-1;
            Int count = 2*triangle(r+1-carry) + (r+1)*(r+1) - triangle(r-d+carry);
            weight = (weight + powers[d-1]*count) % mod;
        }
        total = (total + weight*ways) % mod;
        // Record the outgoing carry before processing the next column.
        for (int i = s; i >= 0; --i) {
            Int a = zero[i], b = i == 0 ? 0 : one[i-1];
            zero[i] = (3*a + b) % mod;
            one[i] = (a + 3*b) % mod;
        }
    }
    return 6*total % mod;
}

int main() {
    std::cout << solve(9898) << '\n';
}
