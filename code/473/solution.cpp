#include <iostream>
#include <vector>

long long extend(const std::vector<long long>& fib, long long limit, int last, long long value) {
    long long total = value;
    // A block uses both positions k and k+3 on the positive side.
    for (int k = 2; k+5 < (int)fib.size(); k += 2) {
        if (k <= last+1) continue;
        long long next = value+fib[k-1]+fib[k+5];
        if (next > limit) break;
        total += extend(fib, limit, k+3, next);
    }
    return total;
}

long long solve(long long limit) {
    std::vector<long long> fib(60);
    fib[1] = 1;
    for (int i = 2; i < (int)fib.size(); i++) fib[i] = fib[i-1]+fib[i-2];
    // Count 1 separately, then branch on whether the pair at k=1 occurs.
    return 1 + extend(fib, limit, 0, 0) + (limit >= 2 ? extend(fib, limit, 1, 2) : 0);
}

int main() {
    std::cout << solve(10000000000L) << '\n';
}
