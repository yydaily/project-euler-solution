#include <iostream>
#include <vector>
using I = long long;

I power(I a, int e, int p) {
    I v = 1;
    while (e > 0) {
        if (e%2 == 1) v = v*a%p;
        a = a*a%p;
        e /= 2;
    }
    return v;
}

int periodic(int p) {
    int size = (p-1)/5;
    I root = 1;
    for (int b = 2; root == 1; ++b) root = power(b,size,p);
    I z[5] = {1};
    int next[5] = {};
    for (int i = 1; i < 5; ++i) z[i] = z[i-1]*root%p;
    for (int i = 0; i < 5; ++i) {
        I target = z[i]*power(z[i]+1,size,p)%p;
        while (z[next[i]] != target) ++next[i];
    }
    int answer = 1;
    for (int i = 0; i < 5; ++i) {
        int j = next[i];
        for (int t = 1; t < 5 && j != i; ++t) j = next[j];
        if (j == i) answer += size;
    }
    return answer;
}

I solve(int n) {
    std::vector<bool> composite(n+1);
    for (int i = 2; i*i <= n; ++i)
        if (!composite[i])
            for (int j = i*i; j <= n; j += i) composite[j] = true;
    I total = 0;
    for (int p = 11; p <= n; p += 10)
        if (!composite[p]) total += periodic(p);
    return total;
}

int main() {
    std::cout << solve(100000000) << '\n';
}
