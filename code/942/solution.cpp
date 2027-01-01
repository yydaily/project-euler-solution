#include <iostream>
#include <vector>
long long solve(int q) {
    const long long mod = 1000000007;
    std::vector<unsigned char> bits((q+7)/8);
    bits[0] = 2;
    for (long long i = 1; i <= q/2; ++i) {
        int pos = i*i%q + 1;
        if (pos < q) bits[pos/8] |= 1 << (pos%8);
    }

    int top = (q-1)/8, high = 1 << ((q-1)%8);
    int mask = (bits[top] & high) ? 255 : 0;
    long long value = (bits[top] ^ mask) & (2*high-1);
    for (int i = top-1; i >= 0; --i)
        value = (256*value + (bits[i] ^ mask)) % mod;
    return value;
}

int main() {
    std::cout << solve(74207281) << '\n';
}
