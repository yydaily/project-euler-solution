#include <iostream>
#include <algorithm>
using I = long long;
const I MOD = 1000000007;

int boxes(int w, int h) {
    if (h < 3) return w == 1 ? 1 : 0;
    if (w == 3) return 0;
    if (w == 4) return h == 3 ? 9 : 40;
    if (w == 5) return h == 3 ? 27 : (h == 4 ? 78 : 136);
    int total = 0;
    for (int a = 0; a < h; ++a)
        for (int c = 0; c < h; ++c)
            total += std::min(w-a,h-c)*std::min(h-a,w-c);
    if (w-h <= 2) total -= 18-8*(w-h);
    return total;
}

I small(int n) {
    I total = 0;
    for (int w = 1; w <= n; ++w)
        for (int h = 1; h <= w; ++h)
            total += (I)boxes(w,h)*(n-w+1)*(n-h+1)*(w == h ? 1 : 2);
    return total;
}

I solve(I n) {
    if (n < 6) return small((int)n);
    int start = 6+(int)(n%2);
    I values[9], inv[10] = {};
    inv[1] = 1;
    for (int i = 2; i <= 9; ++i)
        inv[i] = MOD - (MOD/i)*inv[(int)(MOD%i)] % MOD;
    for (int i = 0; i < 9; ++i) values[i] = small(start+2*i) % MOD;
    I x = (n-start)/2 % MOD, choose = 1, total = 0;
    for (int i = 0; i < 9; ++i) {
        total = (total + choose*values[0]) % MOD;
        for (int j = 0; j < 8-i; ++j)
            values[j] = (values[j+1]+MOD-values[j]) % MOD;
        choose = choose*(x+MOD-i) % MOD * inv[i+1] % MOD;
    }
    return total;
}

int main() {
    std::cout << solve(1000000000000000000) << '\n';
}
