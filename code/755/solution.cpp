#include <iostream>
#include <vector>
#include <functional>
#include <unordered_map>

long long solve(long long n) {
    std::vector<long long> fib = {1, 2};

    while (fib.back() <= n) {
        int k = (int)fib.size();
        fib.push_back(fib[k-1] + fib[k-2]);
    }

    std::unordered_map<long long, long long> memo;
    std::function<long long(long long)> count = [&](long long x) -> long long {
        if (x <= 0) return x == 0 ? 1 : 0;
        if (memo.count(x)) return memo[x];
        int i = 0;
        while (fib[i+1] <= x) ++i;
        long long result = (1LL << i) + count(x - fib[i])
                    - count(fib[i+1] - 3 - x);
        memo[x] = result;
        return result;
    };
    return count(n);
}

int main() {
    std::cout << solve(10000000000000LL) << '\n';
}
