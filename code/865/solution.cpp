#include <iostream>
#include <vector>
long long solve(int n) {
    const long long mod = 998244353;
    int size = n/3;
    std::vector<long long> inner(size+1), square(size+1), all(size+1);
    inner[0] = all[0] = 1;
    long long answer = 0;
    for (int k = 1; k <= size; ++k) {
        for (int j = 0; j < k; ++j)
            square[k-1] = (square[k-1]+inner[j]*inner[k-1-j])%mod;
        long long a = 0, b = 0;
        for (int j = 0; j < k; ++j) {
            a = (a+square[j]*inner[k-1-j])%mod;
            b = (b+square[j]*all[k-1-j])%mod;
        }
        inner[k] = 9*a%mod;
        all[k] = 10*b%mod;
        answer = (answer+9*b)%mod;  // No leading zero.
    }
    return answer;
}

int main() {
    std::cout << solve(10000) << '\n';
}
