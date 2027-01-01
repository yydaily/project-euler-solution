#include <iostream>
#include <unordered_map>
#include <vector>
#include <stdexcept>
using Int = long long;
constexpr Int mod = 123456789;
Int sums[425];
std::unordered_map<Int,Int> memo;

Int nextTerm(Int value, Int m) {
    Int x = (value + m - 1) % m;
    return (x*x % m * x + 2) % m;
}

void prepare() {
    Int outer[33760] = {};
    for (int i = 1; i <= 33759; ++i) outer[i] = nextTerm(outer[i-1],mod);
    if (outer[54] != outer[33759]) throw std::logic_error("outer period");
    Int x = 0, atFour = 0;
    for (int i = 1; i <= 424; ++i) {
        x = nextTerm(x,33705);
        if (i == 4) atFour = x;
        Int index = i <= 4 ? x : 54 + (x+33705-54) % 33705;
        sums[i] = (sums[i-1] + outer[(int)index]) % mod;
    }
    if (x != atFour) throw std::logic_error("inner period");
}

Int prefix(Int n) {
    if (n <= 4) return sums[(int)n];
    Int cycles = (n-4)/420;
    return (sums[4+(int)((n-4)%420)] + cycles*(sums[424]-sums[4])) % mod;
}

std::vector<Int> small;

void prepareCounts(Int n) {
    Int split = 1;
    while (split*split*split < n) ++split;
    int bound = (int)(n/split);
    small.resize(bound+1);
    for (int k = 1; k <= bound; ++k) small[k] = k;
    for (int p = 2; p <= bound; ++p) {
        if (small[p] != p) continue;
        for (int k = p; k <= bound; k += p) small[k] -= small[k]/p;
    }
    // Extending the square to side k adds two copies of phi(k).
    for (int k = 2; k <= bound; ++k) small[k] = small[k-1] + 2*small[k];
}

Int coprime(Int n) {
    if (n < (Int)small.size()) return small[n];
    auto it = memo.find(n);
    if (it != memo.end()) return it->second;
    Int count = n*n;
    for (Int i = 2; i <= n; ) {
        Int q = n/i, j = n/q;
        count -= (j-i+1)*coprime(q);
        i = j+1;
    }
    memo[n] = count;
    return count;
}

Int solve(Int n) {
    prepare();
    prepareCounts(n);
    Int total = 0;
    for (Int i = 1; i <= n; ) {
        Int q = n/i, j = n/q;
        total = (total + coprime(q) % mod * (prefix(j)-prefix(i-1))) % mod;
        i = j+1;
    }
    return (total + mod) % mod;
}

int main() {
    std::cout << solve(100000000) << '\n';
}
