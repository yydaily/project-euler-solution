#include <iostream>
#include <vector>

long long solve(long long n) {
    std::vector<long long> fib(90), sums(90);
    fib[0] = sums[0] = 1;
    fib[1] = 2;
    sums[1] = 3;
    int i = 1;
    while (fib[i]+fib[i-1] <= n) {
        sums[i+1] = sums[i]+sums[i-1]+fib[i];
        fib[i+1] = fib[i]+fib[i-1];
        ++i;
    }
    long long ans = 0;
    for (; i >= 0; --i) {
        if (fib[i] <= n) {
            ans += sums[i];
            n -= fib[i];
        }
    }
    return ans;
}

int main() {
    std::cout << solve(23416728348467685LL) << '\n';
}
