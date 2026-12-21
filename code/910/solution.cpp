#include <iostream>
#include <vector>
int power(int x, int exponent, int mod) {
    long long value = 1, base = x;
    while (exponent != 0) {
        if (exponent % 2 != 0) value = value * base % mod;
        base = base * base % mod;
        exponent /= 2;
    }
    return (int)value;
}

int residue(int a, int b, int c, int d, int mod) {
    std::vector<int> table(mod), out(mod), temp(mod);
    for (int x = 0; x < mod; ++x)
        table[x] = (int)((long long)power(x,c,mod)*(x+1) % mod);
    for (int layer = 0; layer <= a; ++layer) {
        for (int x = 0; x < mod; ++x)
            out[x] = (int)((long long)x*table[x] % mod);
        int repeats = b + (layer == 0 ? 1 : 0);
        while (repeats != 0) {
            if (repeats % 2 != 0)
                for (int x = 0; x < mod; ++x) out[x] = table[out[x]];
            repeats /= 2;
            if (repeats != 0) {
                for (int x = 0; x < mod; ++x) temp[x] = table[table[x]];
                table.swap(temp);
            }
        }
        table.swap(out);
    }
    return table[d % mod];
}

int solve() {
    int a = residue(12,345678,9012345,678,512);
    int b = residue(12,345678,9012345,678,1953125);
    while (b % 512 != a) b += 1953125;
    return (b+90) % 1000000000;
}

int main() {
    std::cout << solve() << '\n';
}
