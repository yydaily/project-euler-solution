#include <iostream>
#include <unordered_map>

long long ways[48];
std::unordered_map<int, long long> memo;

long long triangles(int n) {
    if (n < 3) return 0;
    int r = (n - 3) % 12;
    long long q = (n - 3) / 12;
    // Each residue class is a cubic. Interpolate by forward differences.
    long long a = ways[r], b = ways[r + 12], c = ways[r + 24], d = ways[r + 36];
    long long choose2 = q * (q - 1) / 2;
    long long choose3 = q * (q - 1) * (q - 2) / 6;
    return a + (b-a)*q + (c-2*b+a)*choose2 + (d-3*c+3*b-a)*choose3;
}

long long primitive(int n) {
    if (memo.count(n)) return memo[n];
    long long total = triangles(n);
    for (int left = 2; left <= n / 3; ) {
        int q = n / left, right = n / q;
        total -= (right - left + 1) * primitive(q);
        left = right + 1;
    }
    memo[n] = total;
    return total;
}

int main() {
    ways[0] = 1;
    for (int step = 1; step <= 4; ++step) {
        for (int i = step; i < 48; ++i) ways[i] += ways[i - step];
    }
    std::cout << primitive(10000000) << '\n';
}
