import React from "react";
import { useNavigate } from "react-router-dom";

type Props = {
    image: string;
    title: string;
    navigateTo: string;
};

export const PromotionCard = React.memo(({ image, title, navigateTo }: Props) => {
    const navigate = useNavigate();

    return (
        <div
            className="w-full h-30 overflow-hidden rounded-xl bg-gray-800 cursor-pointer hover:opacity-90 transition"
            onClick={() => navigate(navigateTo)}
        >
            <img
                src={image}
                alt={title}
                className="w-full h-full object-cover"
                loading="lazy"
            />
        </div>
    );
});
