#include <iostream>
#include <vector>
#include <iomanip>

const long long MOD = 1000000000;

long long expected(long long k, long long a, long long b, long long c, long long crossings, long long power) {
    // Directed walks b -> a and a -> c, plus the extra round trips.
    long long first = (b-a)*(2*k-a-b)+(c-a)*(a+c-2);
    long long extra = (k-1)*(c-a)%MOD*(crossings+power-3)%MOD;
    return ((first+extra)%MOD+MOD)%MOD;
}

long long solve(int limit) {
    long long k = 1, a = 1, b = 1, c = 1, power = 1;
    long long cross = 1, same = 0, total = 0;
    for (int n = 1; n <= limit; n++) {
        k = k*10%MOD;
        a = a*3%MOD;
        b = b*6%MOD;
        c = c*9%MOD;
        power = power*2%MOD;
        total += expected(k,a,b,c,cross,power);
        long long next = (cross+same)%MOD;
        same = 2*cross%MOD;
        cross = next;
    }
    return total%MOD;
}

int main() {
    std::cout << std::setw(9) << std::setfill('0') << solve(10000) << '\n';
}
