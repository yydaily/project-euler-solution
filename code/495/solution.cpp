#include <iostream>
#include <vector>

const int MOD = 1000000007;
std::vector<std::vector<int>> rows;
std::vector<int> exponents, inv;

long long partitions(int left, int minimum, int repeat, int depth) {
    if (left == 0) {
        long long value = 1;
        for (int e : exponents) value = value*rows[depth][e]%MOD;
        return value;
    }
    long long total = 0;
    for (int len = minimum; len <= left; len++) {
        if (depth == 0 && len > exponents.back()) break;
        if (len < left && left < 2*len) continue;
        int copies = len == minimum ? repeat+1 : 1;
        if (len == left) {
            // Only the requested coefficients are read at a leaf.
            for (int e : exponents) {
                long long acc = 0;
                for (int j = e; j >= 0; j -= len) acc += rows[depth][j];
                rows[depth+1][e] = (int)(acc%MOD);
            }
        } else {
            // Append a factor 1/(1-x^len) to the generating function.
            for (int e = 0; e <= exponents[0]; e++) {
                int v = rows[depth][e];
                if (e >= len) v += rows[depth+1][e-len];
                rows[depth+1][e] = v >= MOD ? v-MOD : v;
            }
        }
        long long value = partitions(left-len, len, copies, depth+1);
        value = value*inv[len]%MOD*inv[copies]%MOD;
        total += len%2 == 1 ? value : -value;
    }
    return (total%MOD+MOD)%MOD;
}

long long solve(int n, int k) {
    std::vector<bool> composite(n+1);
    exponents.clear();

    for (int p = 2; p <= n; p++) {
        if (composite[p]) continue;
        for (int j = p*p; j <= n; j += p) composite[j] = true;
        int e = 0;
        for (int q = n/p; q > 0; q /= p) e += q;
        exponents.push_back(e);
    }
    inv.resize(k+1);

    inv[1] = 1;
    for (int i = 2; i <= k; i++)
        inv[i] = (int)(MOD-(long long)(MOD/i)*inv[MOD%i]%MOD);
    rows.assign(k+1, std::vector<int>(exponents[0]+1));
    rows[0][0] = 1;
    return partitions(k, 1, 0, 0);
}

int main() {
    std::cout << solve(10000, 30) << '\n';
}
