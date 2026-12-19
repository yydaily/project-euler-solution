#include <iostream>
#include <vector>

const long long MOD = 1000000007;

long long power(long long x, int k) {
    long long result = 1;
    x = (x+MOD)%MOD;
    for (; k > 0; k >>= 1) {
        if ((k&1) != 0) result = result*x%MOD;
        x = x*x%MOD;
    }
    return result;
}

long long solve(int n, int k) {
    std::vector<int> sg(n/2);
    int index = 1;
    for (int p = 3; p < n; p += 2) {
        if (sg[p/2] != 0) continue;
        ++index;
        for (int i = p/2; i < n/2; i += p)
            if (sg[i] == 0) sg[i] = index;
    }
    int size = 1;
    while (size <= index) size *= 2;
    std::vector<long long> counts(size);
    counts[0] = (n-1)/2;
    sg[0] = 1;
    for (int g : sg) ++counts[g];

    // A single Walsh transform diagonalizes every XOR convolution.
    for (int step = 1; step < size; step *= 2) {
        for (int i = 0; i < size; i += 2*step) {
            for (int j = i; j < i+step; ++j) {
                long long a = counts[j], b = counts[j+step];
                counts[j] = a+b;
                counts[j+step] = a-b;
            }
        }
    }
    long long total = 0;
    for (long long x : counts) total += power(x,k);
    return total%MOD*power(size, (int)MOD-2)%MOD;
}

int main() {
    std::cout << solve(10000000, 10000000) << '\n';
}
