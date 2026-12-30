#include <iostream>
#include <vector>

const int MOD = 1000000007;
const int DEG = 50;
const int SMALL = 10000;
long long choose[DEG+2][DEG+2], inv[DEG+2];

long long sums[SMALL+1][DEG+1], weights[16][DEG+1];
long long scratch[DEG+1];
std::vector<int> primes;
std::vector<std::vector<int>> prefix;
int count;

void powerSums(long long q, long long* row) {
    row[0] = q%MOD;
    long long x = (q+1)%MOD, value = x;
    for (int k = 1; k <= DEG; ++k) {
        value = value*x%MOD;
        long long s = value-1;
        for (int j = 0; j < k; ++j) s -= choose[k+1][j]*row[j]%MOD;
        row[k] = (s%MOD+MOD)*inv[k+1]%MOD;
    }
}

long long visit(long long q, int start, int level) {
    // q = floor(n/d). The shared scratch row is used before recursion.
    if (q > SMALL) powerSums(q, scratch);
    long long* row = q > SMALL ? scratch : sums[(int)q];
    long long total = 0;
    for (int k = 1; k <= DEG; ++k) total += row[k]*weights[level][k]%MOD;
    for (int i = start; i < count; ) {
        long long p = primes[i], child = q/(p*p);
        if (child == 0) break;
        int end = i+1;
        // No higher power or larger prime is possible below these leaves.
        if (child < p) {
            long long limit = q/child;
            while (end < count && (long long)primes[end]*primes[end] <= limit) ++end;
        }
        for (int k = 1; k <= DEG; ++k) {
            long long factor = prefix[end][k]-prefix[i][k]+MOD;
            weights[level+1][k] = weights[level][k]*factor%MOD;
        }
        for (; child > 0; child /= p)
            total += visit(child, end, level+1);
        i = end;
    }
    return total%MOD;
}

long long solve() {
    const int limit = 1000000;
    std::vector<bool> composite(limit+1);
    primes.resize(limit);count = 0;
    for (int p = 2; p <= limit; ++p) {
        if (composite[p]) continue;
        primes[count++] = p;
        if (p <= limit/p)
            for (int i = p*p; i <= limit; i += p) composite[i] = true;
    }
    inv[1] = 1;
    choose[0][0] = 1;
    for (int i = 1; i <= DEG+1; ++i) {
        if (i > 1) inv[i] = MOD-MOD/i*inv[MOD%i]%MOD;
        choose[i][0] = 1;
        for (int j = 1; j <= i; ++j)
            choose[i][j] = (choose[i-1][j]+choose[i-1][j-1])%MOD;
    }
    prefix.assign(count+1, std::vector<int>(DEG+1));
    for (int i = 0; i < count; ++i) {
        long long v = 1;
        for (int k = 1; k <= DEG; ++k) {
            v = v*primes[i]%MOD;
            prefix[i+1][k] = (int)((prefix[i][k]+v-v*v%MOD+MOD)%MOD);
        }
    }
    for (int q = 1; q <= SMALL; ++q) {
        long long value = 1;
        for (int k = 0; k <= DEG; ++k) {
            sums[q][k] = (sums[q-1][k]+value)%MOD;
            value = value*q%MOD;
        }
    }
    for (int k = 1; k <= DEG; ++k) weights[0][k] = 1;
    return visit((long long)limit*limit, 0, 0);
}

int main() {
    std::cout << solve() << '\n';
}
