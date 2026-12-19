#include <iostream>
#include <vector>

const int N = 90;
long long mod[N+1];
long long memo[118098];

int prefix(long long x, long long path[]) {
    int len = 0;
    while ((x & (x-1)) != 0) {
        if (len == N) return 0;
        path[len++] = x;
        x = x%2 == 0 ? x/2 : 3*x+1;
    }
    return len;
}

bool reversedPair(long long path[], int len) {
    long long num = 1, den = 1;
    for (int i = 1; i < len; i++) {
        if (path[i-1]%2 == 1) num *= 3;
        else if (den < (1LL<<60)) den *= 2;
        // 35 odd steps leave at most 54 even steps, hence no reversal.
        if (num > (1LL<<54)) return false;
        if (num < den && path[i] > path[0]) return true;
    }
    return false;
}

long long ancestors(long long x, int steps) {
    if (steps == 0 || x%3 == 0) return 1;
    // Cache at one depth, where the residue table is small.
    if (steps == 20 && memo[(int)x] != 0) return memo[(int)x];
    long long m = mod[steps-1];
    long long total = ancestors(2*x%m, steps-1);
    if (x%6 == 4) total += ancestors((x-1)/3%m, steps-1);
    if (steps == 20) memo[(int)x] = total;
    return total;
}

long long solve() {
    long long a = 0, b = 1;
    for (int i = 0; i < N; i++) {
        long long next = a+b;
        a = b;
        b = next;
    }
    mod[0] = 2;
    for (int i = 1; i <= 75; i++) mod[i] = mod[i-1]*(i%2 == 1 ? 3 : 1);

    // Every reversal must visit a value below 400.
    long long path[N];
    int bound = 0;
    for (int i = 3; i < 400; i++) {
        int len = prefix(i,path);
        for (int j = 0; j < len; j++)
            if (path[j] > bound) bound = (int)path[j];
    }
    std::vector<bool> bad(bound+1);
    for (int i = 3; i <= bound; i++) {
        int len = prefix(i,path);
        bad[i] = reversedPair(path,len);
    }
    for (int i = 3; i <= bound; i++) {
        if (!bad[i]) continue;
        int len = prefix(i,path);
        bool last = true;
        for (int j = 1; j < len; j++)
            if (path[j] <= bound && bad[(int)path[j]]) last = false;
        if (last) a += ancestors(i,N-len);
    }
    return a;
}

int main() {
    std::cout << solve() << '\n';
}
