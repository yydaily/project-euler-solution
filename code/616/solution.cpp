#include <iostream>
#include <vector>

long long solve(int size) {
    long long limit = (long long)size * size;
    std::vector<bool> composite(size+65), power(size+1);
    for (int p = 2; p*p <= size+64; ++p)
        if (!composite[p])
            for (int i = p*p; i <= size+64; i += p) composite[i] = true;

    long long total = 0;
    for (int a = 2; a <= size; ++a) {
        if (power[a]) continue;
        long long x = (long long)a*a;
        for (int b = 2; x <= limit; ++b) {
            if (x <= size) power[(int)x] = true;
            if (x != 16 && (composite[a] || composite[b])) total += x;
            if (x > limit/a) break;
            x *= a;
        }
    }
    return total;
}

int main() {
    std::cout << solve(1000000) << '\n';
}
