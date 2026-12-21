#include <iostream>
#include <unordered_map>
std::unordered_map<int, long long> cache;

long long oddMertens(int n) {
    if (n == 0) return 0;
    if (cache.count(n)) return cache[n];
    long long total = 1;
    for (int i = 3; i <= n; ) {
        int q = n/i, end = n/q;
        total -= ((end+1)/2 - i/2) * oddMertens(q);
        i = end+1;
    }
    cache[n] = total;
    return total;
}

long long count(int limit, int kind) {
    long long total = 0;
    for (int i = 1; i <= limit; ) {
        int q = limit/i, end = limit/q;
        long long t = kind == 1 ? q : (kind == 2 ? (q+1)/2 : (q-1)/2);
        total += (oddMertens(end)-oddMertens(i-1)) * (t*t/4);
        i = end+1;
    }
    return total;
}

long long solve(int n) {
    return count(n/4+1, 1) + count(n/2+1, 2) + count(n+1, 4);
}

int main() {
    std::cout << solve(100000000) << '\n';
}
