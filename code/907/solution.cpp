#include <iostream>
#include <array>
using Int = long long;
using Row = std::array<Int, 8>;
constexpr Int mod = 1000000007;

Row multiply(const Row& a, const Row& b) {
    Row rule = {-1,1,-3,4,-4,5,-3,2};
    Int t[15] = {};
    for (int i = 0; i < 8; ++i)
        for (int j = 0; j < 8; ++j)
            t[i+j] = (t[i+j] + a[i]*b[j]) % mod;
    for (int k = 14; k >= 8; --k)
        for (int j = 0; j < 8; ++j)
            t[k-8+j] = (t[k-8+j] + rule[j]*t[k] + 4*mod) % mod;
    Row result;
    for (int i = 0; i < 8; ++i) result[i] = t[i];
    return result;
}

Int solve(int n) {
    Row start = {2,6,12,16,22,36,58,82};
    Row acc = {1}, x = {0,1};
    for (int e = n-2; e > 0; e /= 2) {
        if (e % 2 == 1) acc = multiply(acc,x);
        x = multiply(x,x);
    }
    Int answer = 0;
    for (int i = 0; i < 8; ++i) answer += acc[i]*start[i];
    return answer % mod;
}

int main() {
    std::cout << solve(10000000) << '\n';
}
