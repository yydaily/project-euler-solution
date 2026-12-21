#include <iostream>
#include <algorithm>
#include <vector>
int solve(int n) {
    int digits[] = {6,2,5,5,4,5,6,3,7,6};
    std::vector<int> product(n+1);
    for (int i = 1; i <= n; ++i)
        product[i] = product[i/10] + digits[i%10];
    for (int i = 2; i <= n/2; ++i)
        for (int j = 2; j <= i && j <= n/i; ++j)
            product[i*j] = std::min(product[i*j], product[i]+product[j]+2);

    int largest = 0;
    for (int c : product) largest = std::max(largest, c);
    std::vector<int> order(n), best(n+1);
    int length = 0;
    for (int c = 2; 2*c+2 < largest; ++c)
        for (int i = 1; i <= n; ++i)
            if (product[i] == c) order[length++] = i;

    int total = 0;
    for (int i = 1; i <= n; ++i) {
        int value = product[i];
        for (int k = 0; k < length; ++k) {
            int a = order[k], cost = product[a];
            if (2*cost+2 >= value) break;
            if (a < i) value = std::min(value, cost+2+best[i-a]);
        }
        best[i] = value;
        total += value;
    }
    return total;
}

int main() {
    std::cout << solve(1000000) << '\n';
}
