#include <iostream>
#include <vector>

const long long MOD = 1000000007;

long long solve(int n) {
    std::vector<long long> a(n+1), half(n+1), middle(n+1);
    std::vector<long long> divisor(n+1), forest(n+1), inv(n+1);
    forest[0] = inv[1] = 1;
    long long prefix = 0;
    for (int i = 1; i <= n; ++i) {
        if (i > 1) inv[i] = MOD-MOD/i*inv[(int)(MOD%i)]%MOD;
        // Q*A=x, Q*H=x+x*H-x*Q/(1-x), Q*middle=x*H(x^2).
        long long ai = i == 1 ? 1 : 0;
        long long hi = ai + half[i-1] - 1;
        long long mi = i%2 == 1 ? half[i/2] : 0;
        for (int k = 1; k*(3*k-1)/2 < i; ++k) {
            int first = k*(3*k-1)/2;
            int sign = k%2 == 1 ? 1 : -1;
            for (int d = first; d <= first+k && d < i; d += k) {
                ai += sign*a[i-d];
                hi += sign*(1+half[i-d]);
                mi += sign*middle[i-d];
            }
        }
        a[i] = (ai%MOD+MOD)%MOD;
        half[i] = (hi%MOD+MOD)%MOD;
        middle[i] = (mi%MOD+MOD)%MOD;
        long long end = a[i]-1;
        long long oriented = (half[i]-end-prefix+2*MOD)%MOD;
        prefix = (prefix+half[i])%MOD;
        long long fixed = middle[i] + (i%2 == 0 ? half[i/2] : 0);
        long long small = 1+(i > 2 ? (i-2)/2 : 0);
        long long center = end-(i > 2 ? i-2 : 0);
        long long trees = (small+center+(oriented+fixed)*500000004+MOD)%MOD;
        for (int j = i; j <= n; j += i)
            divisor[j] = (divisor[j]+i*trees)%MOD;
        for (int j = 1; j <= i; ++j)
            forest[i] = (forest[i]+divisor[j]*forest[i-j])%MOD;
        forest[i] = forest[i]*inv[i]%MOD;
    }
    return forest[n];
}

int main() {
    std::cout << solve(2019) << '\n';
}
