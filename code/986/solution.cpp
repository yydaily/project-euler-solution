#include <iostream>
#include <algorithm>
#include <vector>
using namespace std;

bool dies(int c, int d, int k) {
    int s = c+d;
    vector<int> a(s);
    a[s-1] = k;
    while (true) {
        for (int round = 0; round < 8; ++round) {
            for (int i = 0; i < d; ++i) a[i] = (a[i]+a[i+c]) >> 1;
            for (int i = d; i < s; ++i) a[i] = (a[i]+a[i-d]) >> 1;
        }
        int low = a[0], high = a[0];
        for (int i = 1; i < s; ++i) {
            low = min(low,a[i]);
            high = max(high,a[i]);
        }
        if (high == 0) return true;
        if (low > 0) return false;
    }
}

int threshold(int c, int d) {
    int low = 0, high = 1;
    while (dies(c,d,high)) {
        low = high;
        high *= 2;
    }
    while (high-low > 1) {
        int mid = (low+high)/2;
        if (dies(c,d,mid)) low = mid;
        else high = mid;
    }
    return low;
}

int divisor(int a, int b) {
    return b == 0 ? a : divisor(b,a%b);
}

long long solve(int limit) {
    vector<int> table(3*limit/2+1);
    for (int i = 1; i <= 3*limit/2; ++i) table[i] = threshold(1,i);
    long long total = 0;
    for (int c = 1; c <= limit; ++c) {
        for (int d = 1; d <= limit; ++d) {
            if (divisor(c,d) != 1) continue;
            int k = d == 1 ? threshold(c,1) : table[d+(c-1)/2];
#ifdef CHECK_ALL
            if (!dies(c,d,k) || dies(c,d,k+1)) return -1;
#endif
            total += (2LL*k+1)*(limit/max(c,d));
        }
    }
    return total;
}

int main() {
    std::cout << solve(160) << '\n';
}
