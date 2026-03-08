document.addEventListener("DOMContentLoaded", function() {
    const customButtonContent = `
            <div class="flex items-center justify-center overflow-hidden rounded-full">
                <div class="overflow-hidden rounded-full" style="width: 32px; height: 32px;">
                    <div class="relative flex items-center justify-center bg-red-500 text-white h-full w-full text-sm">
                        <div class="indent-[0.1em] tracking-widest">自定义</div>
                    </div>
                </div>
            </div>
        `;

    // 创建一个 MutationObserver 观察 DOM 变化
    const observer = new MutationObserver(function(mutationsList, observer) {
        // 使用选择器查找目标按钮
        const targetButton = document.querySelector('button[data-testid="profile-button"]');
        if (targetButton) {
            console.log("找到目标按钮，替换内容");

            // 替换按钮内容
            targetButton.innerHTML = customButtonContent;

            // 可选：停止观察，避免不必要的性能开销
            observer.disconnect();
        }
    });

    // 开始观察整个文档的 DOM 变化
    observer.observe(document.body, { childList: true, subtree: true });
});