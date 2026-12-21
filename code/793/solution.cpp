#include <iostream>
#include <algorithm>
#include <vector>

long long solve(int n) {
    std::vector<long long> a(n);
    a[0] = 290797;
    for (int i = 1; i < n; ++i) a[i] = a[i-1]*a[i-1] % 50515093;
    std::sort(a.begin(), a.end());

    long long rank = (1LL*n*(n-1)/2+1)/2;
    long long low = a[0]*a[1], high = a[n-2]*a[n-1];
    while (low < high) {
        long long mid = (low+high)/2, count = 0;
        int j = n-1;
        for (int i = 0; i < j; ++i) {
            while (j > i && a[i]*a[j] > mid) --j;
            count += j-i;
        }
        if (count >= rank) high = mid;
        else low = mid+1;
    }
    return low;
}

int main() {
    std::cout << solve(1000003) << '\n';
}
