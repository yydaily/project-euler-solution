#include <iostream>
#include <array>
#include <unordered_map>
#include <vector>
#include <stdexcept>
const long long mod = 1000000007;
const int period = 15625000;

// Extract digits from the units place up to the first pivot.
long long delta(long long x, int width) {
    int d[11];
    for (int i = 0; i < width; ++i) {
        d[i] = x % 10;
        x /= 10;
        if (i == 0 || d[i] >= d[i-1]) continue;
        int j = 0;
        while (d[j] <= d[i]) ++j;
        long long diff = d[j] - d[i];
        int pivot = d[i];
        for (int k = 0; k < i; ++k)
            diff = diff*10 + (k == j ? pivot : d[k]) - d[i-1-k];
        return diff;
    }
    return -1;
}

long long residues(long long x, long long n) {
    std::unordered_map<long long, int> seen;
    std::vector<long long> prefix = {0};
    int count = 0;
    while (count < n && !seen.count(x)) {
        seen[x] = count++;
        prefix.push_back((prefix.back() + x) % mod);
        x = (x*x + 2) % mod;
    }
    if (count == n) return prefix[count];
    int start = seen[x], len = count - start;
    long long cycles = (n - start) / len;
    int rem = (n - start) % len;
    return (prefix[start+rem] + cycles % mod * (prefix[count] - prefix[start])) % mod;
}

long long solve(long long n) {
    long long total = 0, x = 0;
    for (int i = 1; i <= 5 && i <= n; ++i) {
        x = x*x + 2;
        int width = 1;
        for (long long t = x; t >= 10; t /= 10) ++width;
        long long diff = delta(x, width);
        if (diff >= 0) total += x + diff;
    }
    if (n <= 5) return total;
    n -= 5;
    total += residues((x*x + 2) % mod, n);
    const int span = 5000;
    const long long base = 1000000, highMod = 100000;
    int rem = (int)(n % period), blocks = rem/span, extra = rem%span;
    long long high = x/base, low = x%base, a = 1, b = 0;
    long long fixed = 0, partial = 0;
    std::vector<std::array<long long,4>> pending;
    for (int i = 1; i <= span; ++i) {
        // The high digits are a*initial_high+b modulo highMod.
        long long square = low*low+2;
        a = 2*low*a % highMod;
        b = (2*low*b + square/base) % highMod;
        low = square%base;
        long long diff = delta(low, 6);
        if (diff < 0) pending.push_back({i, low, a, b});
        else fixed += diff;
        if (i == extra) partial = fixed;
    }
    if (low != x%base) throw std::logic_error("invalid low period");
    long long block = fixed*(period/span);
    partial += fixed*blocks;
    for (int j = 0; j < period/span; ++j) {
        for (const auto& row : pending) {
            long long h = (row[2]*high + row[3]) % highMod;
            long long diff = delta(h*base+row[1], 11);
            if (diff < 0) throw std::logic_error("unresolved pivot");
            block += diff;
            if (j < blocks || (j == blocks && row[0] <= extra)) partial += diff;
        }
        high = (a*high+b) % highMod;
    }
    if (high != x/base) throw std::logic_error("invalid period");
    return (total + mod + (n / period) % mod * (block % mod) + partial) % mod;
}

int main() {
    std::cout << solve(10000000000000000) << '\n';
}
