#include <iostream>
#include <unordered_map>
#include <vector>
std::unordered_map<int, long long> cache;
std::vector<int> small(1);

void prepare(int n) {
    int split = 1;
    while (1LL*split*split*split < n) ++split;
    int size = (n/split+1)/2;
    // Entry i represents the odd number 2*i-1.
    small.assign(size+1, 0);
    if (size) small[1] = 1;
    for (int i = 1; i <= size; ++i) {
        int mu = small[i], step = 2*i-1;
        if (mu != 0)
            for (int j = i+step; j <= size; j += step) small[j] -= mu;
        small[i] += small[i-1];
    }
}

long long oddMertens(int n) {
    if ((n+1)/2 < (int)small.size()) return small[(n+1)/2];
    auto it = cache.find(n);
    if (it != cache.end()) return it->second;
    long long total = 1;
    for (int i = 3; i <= n; ) {
        int q = n/i, count = (n/q-i)/2+1;
        total -= count * oddMertens(q);
        i += 2*count;
    }
    cache[n] = total;
    return total;
}

long long count(int limit, int kind) {
    long long total = 0, prev = 0;
    for (int i = 1; i <= limit; ) {
        int q = limit/i;
        long long t = kind == 1 ? q : (kind == 2 ? (q+1)/2 : (q-1)/2);
        if (t < 2) break;
        int end = limit/q;
        long long curr = oddMertens(end);
        total += (curr-prev) * (t*t/4);
        prev = curr;
        i = (end+1) | 1;
    }
    return total;
}

long long solve(int n) {
    prepare(n+1);
    return count(n/4+1, 1) + count(n/2+1, 2) + count(n+1, 4);
}

int main() {
    std::cout << solve(100000000) << '\n';
}
