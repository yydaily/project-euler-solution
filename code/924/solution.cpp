#include <iostream>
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
    long long start = x, block = 0, partial = 0;
    int rem = n % period;
    for (int i = 1; i <= period; ++i) {
        // The square of the high part is divisible by 10^12.
        long long low = x % 1000000;
        x = (low*(2*x - low) + 2) % 100000000000LL;
        long long diff = delta(x, 11);
        if (diff < 0) throw std::logic_error("unresolved pivot");
        block += diff;
        if (i == rem) partial = block;
    }
    if (x != start) throw std::logic_error("invalid period");
    return (total + mod + (n / period) % mod * (block % mod) + partial) % mod;
}

int main() {
    std::cout << solve(10000000000000000) << '\n';
}
