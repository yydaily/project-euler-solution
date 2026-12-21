#include <iostream>
#include <vector>
#include <iomanip>
#include <algorithm>

void mark(std::vector<unsigned char>& cost, int size, int k) {
    cost[std::min(k, size-k)] = 3;
}

int solve(int n) {
    int size = n*n;
    std::vector<unsigned char> cost(size/2+1, 4);

    for (int a = 1; a <= n; ++a) {
        for (int b = a; b <= n; ++b) mark(cost, size, a*b);
        for (int b = 1; b < n-a; ++b) {
            int c = n-a-b, ab = 2*a*b;
            mark(cost, size, a*a+b*b);
            mark(cost, size, a*a+b*b+c*c);
            mark(cost, size, a*b+b*c+c*a);
            mark(cost, size, ab);
            mark(cost, size, a*a+ab);
            mark(cost, size, c*c+ab);
            mark(cost, size, a*a+c*c+ab);
        }
    }
    for (int a = 1; a < n; ++a) {
        cost[std::min(a*a, size-a*a)] = 2;
        cost[2*a*(n-a)] = 2;
    }
    cost[0] = 1;
    int total = 0;
    for (int v : cost) total += 2*v;
    return total - (size%2 == 0 ? cost[size/2] : 0);
}

int main() {
    std::cout << solve(10000) << '\n';
}
